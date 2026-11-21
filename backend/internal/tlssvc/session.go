package tlssvc

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	tsTLS "github.com/blue-cloud-net/tongsuo-go/tls"
)

// errNoSession 表示连接不可用或尚未完成握手，拿不到会话。
var errNoSession = errors.New("tlssvc: session unavailable")

// SessionCache 是**跨连接**的客户端会话缓存。
//
// 上游的 `tls.SessionCache` 接口以 `*tls.SessionState` 为值类型，
// 那是上游类型；本包的对外结构体**不出现上游类型**（见包注释），
// 因此这里用一层薄包装把上游缓存藏在内部。
//
// 用途：会话恢复**必须**跨连接才谈得上 ——
// 同一把钥匙开两次门不算复用，只有第二次连接**真正**恢复了第一次的会话才算。
// 因此调用方要把同一个缓存实例传给两次握手。
type SessionCache struct {
	// inner 是上游缓存。
	inner tsTLS.SessionCache
	// policyID 是共享验证策略的标识。
	//
	// 上游默认按**配置实例**隔离会话（每个 `tls.Config` 一个随机作用域），
	// 而本包的每次握手都新建配置 —— 那样缓存永远命中不了。
	// 因此这里给每个缓存实例一个稳定标识：共享同一缓存即共享同一策略。
	policyID string
}

// NewSessionCache 创建一个有界 LRU 会话缓存。
//
// capacity 是最多保留的会话数；非正数时由上游按其默认值处理。
func NewSessionCache(capacity int) (*SessionCache, error) {
	inner, err := tsTLS.NewSessionCache(capacity)
	if err != nil {
		return nil, err
	}
	return &SessionCache{inner: inner, policyID: newPolicyID()}, nil
}

// newPolicyID 生成一个随机的策略标识。
func newPolicyID() string {
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		// 熵源不可用时退回固定值：作用域退化为「按参数隔离」，
		// 会话仍然可用，只是不再区分同参数的不同缓存实例。
		return "toolbit/default"
	}
	return "toolbit/" + hex.EncodeToString(token[:])
}

// SessionInfo 是可恢复会话的对外快照（不含上游类型，也不含句柄）。
type SessionInfo struct {
	// Resumable 报告会话是否处于可恢复状态。
	//
	// 它只说明「原生允许恢复」，**不保证**下一次握手一定被接受。
	Resumable bool
	// HasTicket 报告是否含票据（TLS 1.3 的会话票据）。
	HasTicket bool
	// ExpiresAt 是会话到期时刻；零值表示上游未给出。
	ExpiresAt time.Time
	// ID 是会话标识的独立副本。
	ID []byte
}

// WaitSession 等待可恢复会话就绪。
//
// **为什么需要它**：TLS 1.3 的会话票据在握手**之后**才送达，
// 刚握手完就去取会话通常会失败；本方法会等到票据到达为止。
// TLS 1.2 的会话 ID 在 ServerHello 里，通常立即可得。
//
// 应用数据最多暂存 64 KiB，超限由上游报错。
//
// ctx 超时或对端先关闭都会返回错误；此时不能据此断言「不支持会话恢复」。
func (s *Session) WaitSession(ctx context.Context) (SessionInfo, error) {
	if s == nil || s.conn == nil {
		return SessionInfo{}, errNoSession
	}
	state, err := s.conn.WaitSession(ctx)
	if err != nil {
		return SessionInfo{}, err
	}
	meta := state.Metadata()
	return SessionInfo{
		Resumable: meta.Resumable,
		HasTicket: meta.HasTicket,
		ExpiresAt: meta.ExpiresAt,
		ID:        append([]byte(nil), meta.ID...),
	}, nil
}
