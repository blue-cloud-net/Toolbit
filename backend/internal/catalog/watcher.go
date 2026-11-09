package catalog

import (
	"context"
	"log/slog"
	"os"
	"time"
)

// DefaultWatchInterval 是热重载的轮询间隔。
//
// 用**轮询**而不是 fsnotify：
//   - 编辑器保存普遍是「写临时文件 + rename」，监听文件本身会丢事件；
//   - 轮询天然规避「文件正被写入」的中间态（读到的就是完整内容或读失败）；
//   - 零新增依赖。
//
// 配置文件的变化频率极低，2 秒的粒度对使用者没有体感差异。
const DefaultWatchInterval = 2 * time.Second

// Watcher 监听目录文件的变化并触发重载。
type Watcher struct {
	// path 是被监听的文件路径。
	path string
	// interval 是轮询间隔。
	interval time.Duration
	// logger 用于记录重载结果。
	logger *slog.Logger
	// onReload 在重载成功时被调用，参数是新的快照。
	onReload func(*Snapshot)
	// lastModTime 是上次成功装载时的修改时间。
	lastModTime time.Time
	// lastSize 是上次成功装载时的字节数。
	lastSize int64
	// lastErr 是上次重载失败的错误文本；用于**抑制重复告警**。
	//
	// 文件非法时每轮询都会重试，若每次都记一条警告会淹没日志。
	// 同一错误只在**首次**出现时告警，错误变化或恢复时再记一条。
	lastErr string
}

// WatcherOptions 是 Watcher 的构造参数。
type WatcherOptions struct {
	// Path 是被监听的文件路径。
	Path string
	// Interval 是轮询间隔；为 0 时用 DefaultWatchInterval。
	Interval time.Duration
	// Logger 用于记录日志；为 nil 时用 slog.Default()。
	Logger *slog.Logger
	// OnReload 在重载成功时被调用。
	OnReload func(*Snapshot)
}

// NewWatcher 构造监听器。
func NewWatcher(opts WatcherOptions) *Watcher {
	interval := opts.Interval
	if interval <= 0 {
		interval = DefaultWatchInterval
	}
	logger := opts.Logger
	if logger == nil {
		logger = slog.Default()
	}
	return &Watcher{
		path:     opts.Path,
		interval: interval,
		logger:   logger,
		onReload: opts.OnReload,
	}
}

// Seed 用当前快照初始化「上次装载」状态，避免启动后立刻重复装载。
func (w *Watcher) Seed(snap *Snapshot) {
	if snap == nil {
		return
	}
	w.lastModTime = snap.ModTime
	w.lastSize = snap.Size
}

// Run 开始轮询，直到 ctx 被取消。
//
// 重载失败（文件不可读、YAML 非法）时**保留旧配置**并记录警告：
// 一次误改不应让服务停摆。
func (w *Watcher) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.check()
		}
	}
}

// check 检查文件是否变化，变化时尝试重载。
func (w *Watcher) check() {
	info, err := os.Stat(w.path)
	if err != nil {
		// 文件被删除或暂时不可读：保留旧配置。
		w.logger.Warn("目录文件不可读，保留当前配置", "path", w.path, "error", err.Error())
		return
	}
	if info.ModTime().Equal(w.lastModTime) && info.Size() == w.lastSize {
		return
	}

	snap, err := LoadFile(w.path)
	if err != nil {
		// 内容非法：保留旧配置，下次轮询会再试一次。
		if err.Error() != w.lastErr {
			w.lastErr = err.Error()
			w.logger.Warn("目录文件重载失败，保留当前配置", "path", w.path, "error", err.Error())
		}
		return
	}

	if w.lastErr != "" {
		// 之前失败过：补一条恢复日志。
		w.logger.Info("工具目录已恢复", "path", w.path, "tools", len(snap.Catalog.Tools))
		w.lastErr = ""
	}

	w.lastModTime = snap.ModTime
	w.lastSize = snap.Size
	w.logger.Info("工具目录已重载",
		"path", w.path,
		"tools", len(snap.Catalog.Tools),
		"hash", snap.Hash,
	)
	if w.onReload != nil {
		w.onReload(snap)
	}
}
