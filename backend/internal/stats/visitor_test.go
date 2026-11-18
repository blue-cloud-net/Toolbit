package stats

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// TestSecretIsStable 验证实例密钥在进程内只生成一次，且跨打开保持不变。
func TestSecretIsStable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stats.db")

	store, err := Open(path, Options{RandomBytes: testRandomBytes})
	if err != nil {
		t.Fatalf("打开统计库失败: %v", err)
	}
	secret, err := store.Secret(context.Background())
	if err != nil {
		t.Fatalf("读取实例密钥失败: %v", err)
	}
	if len(secret) != SecretSize {
		t.Fatalf("密钥长度 = %d，期望 %d", len(secret), SecretSize)
	}
	// 第二次读取应命中缓存，返回同一份。
	again, err := store.Secret(context.Background())
	if err != nil {
		t.Fatalf("再次读取实例密钥失败: %v", err)
	}
	if string(again) != string(secret) {
		t.Error("同一实例两次读取的密钥不一致")
	}
	_ = store.Close()

	// 重新打开同一数据库，密钥应保持不变（累计访客因此可跨重启延续）。
	store2, err := Open(path, Options{RandomBytes: testRandomBytes})
	if err != nil {
		t.Fatalf("重新打开统计库失败: %v", err)
	}
	defer func() { _ = store2.Close() }()
	reopened, err := store2.Secret(context.Background())
	if err != nil {
		t.Fatalf("重新打开后读取密钥失败: %v", err)
	}
	if string(reopened) != string(secret) {
		t.Error("重新打开后密钥发生变化，累计访客会被重置")
	}
}

// TestLiveWindowCountsDistinctVisitors 验证实时窗口的去重与过期。
func TestLiveWindowCountsDistinctVisitors(t *testing.T) {
	now := time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC)
	live := NewLiveWithClock(func() time.Time { return now })

	live.Observe("visitor-a")
	live.Observe("visitor-a")
	live.Observe("visitor-b")
	if got := live.Count(); got != 2 {
		t.Errorf("窗口内访客数 = %d，期望 2", got)
	}

	// 空键不计入。
	live.Observe("")
	if got := live.Count(); got != 2 {
		t.Errorf("空键不应计入，访客数 = %d，期望 2", got)
	}

	// 超出窗口后应被清理。
	now = now.Add(LiveWindow + time.Second)
	if got := live.Count(); got != 0 {
		t.Errorf("过期后访客数 = %d，期望 0", got)
	}
	if got := live.Len(); got != 0 {
		t.Errorf("过期条目应被清理，保留数 = %d，期望 0", got)
	}
}

// TestIsCrawler 验证爬虫特征的识别。
func TestIsCrawler(t *testing.T) {
	crawlers := []string{
		"Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)",
		"Mozilla/5.0 (compatible; bingbot/2.0)",
		"curl/8.5.0",
		"Wget/1.21",
		"python-requests/2.32.0",
		"HeadlessChrome/120.0.0.0",
	}
	for _, ua := range crawlers {
		if !IsCrawler(ua) {
			t.Errorf("UA %q 应被判定为爬虫", ua)
		}
	}

	humans := []string{
		"",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15",
	}
	for _, ua := range humans {
		if IsCrawler(ua) {
			t.Errorf("UA %q 不应被判定为爬虫", ua)
		}
	}
}
