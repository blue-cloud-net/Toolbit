package catalog

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// validCatalog 是一份最小可用的目录 YAML。
const validCatalog = `version: 1
categories:
  - slug: encoding
    icon: code
tools:
  - slug: demo
    category: encoding
    enabled: true
    rateClass: light
    maxBodyBytes: 1024
    timeoutMs: 1000
    sensitive: false
    autoRun: false
    wide: false
`

// invalidCatalog 是一份非法目录 YAML。
const invalidCatalog = `version: 1
categories:
  - slug: encoding
    icon: code
tools:
  - slug: demo
    category: nope
    enabled: true
    rateClass: light
    maxBodyBytes: 1024
    timeoutMs: 1000
`

func TestLoadEmbeddedSnapshot(t *testing.T) {
	snap, err := LoadEmbedded()
	if err != nil {
		t.Fatalf("装载内嵌目录失败：%v", err)
	}
	if snap.Source != SourceEmbedded {
		t.Errorf("来源 = %s，期望 embedded", snap.Source)
	}
	if snap.Path != "" {
		t.Errorf("内嵌目录不应有路径，实际 %q", snap.Path)
	}
	if snap.Hash == "" {
		t.Error("内嵌目录应有内容哈希")
	}
	if snap.LoadedAt.IsZero() {
		t.Error("内嵌目录应有装载时刻")
	}
}

func TestLoadFileSnapshot(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tools.yaml")
	if err := os.WriteFile(path, []byte(validCatalog), 0o600); err != nil {
		t.Fatalf("写入目录文件失败：%v", err)
	}

	snap, err := LoadFile(path)
	if err != nil {
		t.Fatalf("装载外部目录失败：%v", err)
	}
	if snap.Source != SourceFile {
		t.Errorf("来源 = %s，期望 file", snap.Source)
	}
	if snap.Path != path {
		t.Errorf("路径 = %q，期望 %q", snap.Path, path)
	}
	if snap.Size == 0 {
		t.Error("外部目录应有文件大小")
	}
	if snap.ModTime.IsZero() {
		t.Error("外部目录应有修改时间")
	}
	if len(snap.Catalog.Tools) != 1 {
		t.Errorf("工具数 = %d，期望 1", len(snap.Catalog.Tools))
	}
}

func TestLoadFileRejectsInvalidContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tools.yaml")
	if err := os.WriteFile(path, []byte(invalidCatalog), 0o600); err != nil {
		t.Fatalf("写入目录文件失败：%v", err)
	}

	if _, err := LoadFile(path); err == nil {
		t.Fatal("非法目录应当报错")
	}
}

func TestLoadFileRejectsMissingFile(t *testing.T) {
	if _, err := LoadFile(filepath.Join(t.TempDir(), "absent.yaml")); err == nil {
		t.Fatal("文件不存在应当报错")
	}
}

// TestHashIsSemantic 断言哈希只取决于目录的**语义**，
// 不取决于 YAML 的排版（注释与空行）。
func TestHashIsSemantic(t *testing.T) {
	dir := t.TempDir()

	withComments := validCatalog + "\n# 这是一行注释\n"
	pathA := filepath.Join(dir, "a.yaml")
	if err := os.WriteFile(pathA, []byte(withComments), 0o600); err != nil {
		t.Fatalf("写入失败：%v", err)
	}
	pathB := filepath.Join(dir, "b.yaml")
	if err := os.WriteFile(pathB, []byte(validCatalog), 0o600); err != nil {
		t.Fatalf("写入失败：%v", err)
	}

	snapA, err := LoadFile(pathA)
	if err != nil {
		t.Fatalf("装载失败：%v", err)
	}
	snapB, err := LoadFile(pathB)
	if err != nil {
		t.Fatalf("装载失败：%v", err)
	}

	if snapA.Hash != snapB.Hash {
		t.Errorf("语义相同的目录哈希应一致：%s != %s", snapA.Hash, snapB.Hash)
	}
}

// TestWatcherReloadsOnChange 断言文件变化后触发重载。
func TestWatcherReloadsOnChange(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tools.yaml")
	if err := os.WriteFile(path, []byte(validCatalog), 0o600); err != nil {
		t.Fatalf("写入失败：%v", err)
	}

	snap, err := LoadFile(path)
	if err != nil {
		t.Fatalf("装载失败：%v", err)
	}

	reloaded := make(chan *Snapshot, 1)
	w := NewWatcher(WatcherOptions{
		Path:   path,
		Logger: slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError})),
		OnReload: func(s *Snapshot) {
			reloaded <- s
		},
	})
	w.Seed(snap)

	// 改写文件内容并推进修改时间（某些文件系统的时间戳精度只到秒）。
	updated := validCatalog + `  - slug: demo2
    category: encoding
    enabled: true
    rateClass: light
    maxBodyBytes: 1024
    timeoutMs: 1000
    sensitive: false
    autoRun: false
    wide: false
`
	if err := os.WriteFile(path, []byte(updated), 0o600); err != nil {
		t.Fatalf("写入失败：%v", err)
	}
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatalf("设置修改时间失败：%v", err)
	}

	w.check()

	select {
	case got := <-reloaded:
		if len(got.Catalog.Tools) != 2 {
			t.Errorf("重载后工具数 = %d，期望 2", len(got.Catalog.Tools))
		}
	default:
		t.Fatal("文件变化后应当触发重载")
	}
}

// TestWatcherKeepsOldConfigOnInvalidFile 断言重载失败时保留旧配置。
func TestWatcherKeepsOldConfigOnInvalidFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tools.yaml")
	if err := os.WriteFile(path, []byte(validCatalog), 0o600); err != nil {
		t.Fatalf("写入失败：%v", err)
	}

	snap, err := LoadFile(path)
	if err != nil {
		t.Fatalf("装载失败：%v", err)
	}

	called := false
	w := NewWatcher(WatcherOptions{
		Path:   path,
		Logger: slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError})),
		OnReload: func(*Snapshot) {
			called = true
		},
	})
	w.Seed(snap)

	if err := os.WriteFile(path, []byte(invalidCatalog), 0o600); err != nil {
		t.Fatalf("写入失败：%v", err)
	}
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatalf("设置修改时间失败：%v", err)
	}

	w.check()

	if called {
		t.Error("重载失败时不应替换配置")
	}
}

// TestWatcherRunStopsOnContextCancel 断言监听器随上下文取消而退出。
func TestWatcherRunStopsOnContextCancel(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tools.yaml")
	if err := os.WriteFile(path, []byte(validCatalog), 0o600); err != nil {
		t.Fatalf("写入失败：%v", err)
	}

	w := NewWatcher(WatcherOptions{
		Path:     path,
		Interval: 10 * time.Millisecond,
		Logger:   slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError})),
	})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		w.Run(ctx)
		close(done)
	}()

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("监听器应当随上下文取消而退出")
	}
}
