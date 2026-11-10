package stats

import (
	"context"
	"sync"
	"time"
)

// LiveWindow 是实时活跃窗口的时长。
//
// 窗口内的独立访客数即「实时在线」：最近 LiveWindow 内
// 有过工具调用的浏览器数。
//
// 没有心跳上报时，滑动窗口是唯一可解释的近似：
// 静止阅读页面的访客**不计入**。
const LiveWindow = 2 * time.Minute

// liveCleanupInterval 是过期条目的清理间隔。
const liveCleanupInterval = 30 * time.Second

// Live 是实时活跃窗口。
//
// 它**不落库**：进程重启后窗口清空。
// 这是刻意的——实时在线是**近似值**，不值得为它引入持久化成本。
type Live struct {
	mu   sync.Mutex
	seen map[string]time.Time
	now  func() time.Time
	// window 是活跃窗口时长，便于测试缩短。
	window time.Duration
}

// NewLive 创建实时活跃窗口。
func NewLive() *Live {
	return &Live{
		seen:   make(map[string]time.Time),
		now:    time.Now,
		window: LiveWindow,
	}
}

// NewLiveWithClock 创建带注入时钟的实时活跃窗口（供测试使用）。
func NewLiveWithClock(now func() time.Time) *Live {
	l := NewLive()
	if now != nil {
		l.now = now
	}
	return l
}

// SetWindow 设置窗口时长（供测试使用）。
func (l *Live) SetWindow(d time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.window = d
}

// Observe 记录一次访客活动。
//
// key 是访客的伪匿名键（缺失时用日盐 IP 哈希）。
// 同一 key 的多次活动只更新最后活跃时间。
func (l *Live) Observe(key string) {
	if key == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.seen[key] = l.now()
}

// Count 返回窗口内的独立访客数。
//
// 过期的条目在本次调用时一并清理，因此计数始终反映当前窗口。
func (l *Live) Count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.pruneLocked()
	return len(l.seen)
}

// StartCleanupLoop 启动后台清理协程。
//
// 收到 ctx 取消后退出。清理只为回收内存，不影响计数语义
// （Count 本身也会清理）。
func (l *Live) StartCleanupLoop(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(liveCleanupInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				l.mu.Lock()
				l.pruneLocked()
				l.mu.Unlock()
			}
		}
	}()
}

// pruneLocked 移除超出窗口的条目。
//
// 调用方必须持有锁。
func (l *Live) pruneLocked() {
	cutoff := l.now().Add(-l.window)
	for key, at := range l.seen {
		if at.Before(cutoff) {
			delete(l.seen, key)
		}
	}
}

// Len 返回当前保留的条目数（含即将过期的）。
//
// 只供测试与内存观测使用。
func (l *Live) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.seen)
}
