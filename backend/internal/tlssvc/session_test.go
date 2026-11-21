package tlssvc

import (
	"context"
	"testing"
	"time"
)

// TestSessionResumptionAcrossConnections 验证会话恢复需要**跨连接**才成立。
//
// 核心断言：
//
//   - 第一次连接拿到可恢复会话，但 `SessionReused` 为 false；
//   - 第二次连接用**同一个**缓存时 `SessionReused` 为 true；
//   - 不共享缓存时不得复用（否则「第二次握手成功」会被误当成「会话复用」）。
func TestSessionResumptionAcrossConnections(t *testing.T) {
	for _, version := range []uint16{VersionTLS12, VersionTLS13} {
		t.Run(VersionName(version), func(t *testing.T) {
			addr, stop := startServer(t, version)
			defer stop()

			cache, err := NewSessionCache(4)
			if err != nil {
				t.Fatalf("创建缓存失败：%v", err)
			}

			opts := Options{
				ServerName:       "localhost",
				MinVersion:       version,
				MaxVersion:       version,
				HandshakeTimeout: 3 * time.Second,
				SessionCache:     cache,
			}

			first, err := dial(t, addr, opts)
			if err != nil {
				t.Fatalf("第一次握手失败：%v", err)
			}
			firstState := first.State()
			if firstState.SessionReused {
				t.Error("第一次连接不应报告会话复用")
			}

			// 等会话就绪：TLS 1.3 的票据在握手之后才到。
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			info, waitErr := first.WaitSession(ctx)
			cancel()
			if waitErr != nil {
				t.Fatalf("等待会话失败：%v", waitErr)
			}
			if !info.Resumable {
				t.Error("会话应可恢复")
			}
			_ = first.Close()

			second, err := dial(t, addr, opts)
			if err != nil {
				t.Fatalf("第二次握手失败：%v", err)
			}
			defer func() { _ = second.Close() }()

			if !second.State().SessionReused {
				t.Error("第二次连接应报告会话复用")
			}
		})
	}
}

// TestSessionNotResumedWithoutSharedCache 验证不共享缓存时不会发生复用。
func TestSessionNotResumedWithoutSharedCache(t *testing.T) {
	addr, stop := startServer(t, VersionTLS12)
	defer stop()

	opts := Options{
		ServerName:       "localhost",
		MinVersion:       VersionTLS12,
		MaxVersion:       VersionTLS12,
		HandshakeTimeout: 3 * time.Second,
	}

	first, err := dial(t, addr, opts)
	if err != nil {
		t.Fatalf("第一次握手失败：%v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	_, waitErr := first.WaitSession(ctx)
	cancel()
	if waitErr != nil {
		t.Fatalf("等待会话失败：%v", waitErr)
	}
	_ = first.Close()

	second, err := dial(t, addr, opts)
	if err != nil {
		t.Fatalf("第二次握手失败：%v", err)
	}
	defer func() { _ = second.Close() }()

	if second.State().SessionReused {
		t.Error("未共享缓存时不应报告会话复用")
	}
}

// TestWaitSessionOnClosedSession 验证已关闭的连接不会给出会话。
func TestWaitSessionOnClosedSession(t *testing.T) {
	addr, stop := startServer(t, VersionTLS12)
	defer stop()

	session, err := dial(t, addr, Options{ServerName: "localhost"})
	if err != nil {
		t.Fatalf("握手失败：%v", err)
	}
	_ = session.Close()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err := session.WaitSession(ctx); err == nil {
		t.Error("已关闭的连接不应拿到会话")
	}
}
