package stats

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
)

// SecretSize 是实例密钥的字节数。
const SecretSize = 32

// Secret 返回本实例的随机密钥。
//
// 密钥在首次访问时生成并写入 `stats_secret` 表，之后只读。
// 它用于派生访客键与日盐：
//
//	visitor_key = HMAC(secret, "visitor|" + 前端随机标识)
//	日盐        = HMAC(secret, "toolbit-salt|" + 日期)
//	ip_day_hash = HMAC(日盐, IP)
//
// 因此**同一实例**内：
//   - 同一浏览器标识始终得到同一访客键（可算累计访客）；
//   - 同一 IP 在同一天始终得到同一日盐哈希（跨日轮换，不可跨日关联）。
//
// 删除统计库会导致密钥变化，访客键随之改变，累计访客「重置」。
//
// 本包**不**依赖密码学层：哈希由调用方（api 层）用 cryptosvc 计算，
// 密钥的随机源也由**装配层**注入（见 Options.RandomBytes）。
func (s *Store) Secret(ctx context.Context) ([]byte, error) {
	s.secretOnce.Do(func() {
		s.secretValue, s.secretErr = s.initSecret(ctx)
	})
	return s.secretValue, s.secretErr
}

// initSecret 串行化密钥的首次创建，避免并发请求各自生成不同的密钥。
func (s *Store) initSecret(ctx context.Context) ([]byte, error) {
	secretMu.Lock()
	defer secretMu.Unlock()
	return s.loadOrCreateSecret(ctx)
}

// loadOrCreateSecret 读取密钥；不存在时生成并写入。
func (s *Store) loadOrCreateSecret(ctx context.Context) ([]byte, error) {
	var existing []byte
	err := s.db.QueryRowContext(ctx, "SELECT secret FROM stats_secret WHERE id = 1").Scan(&existing)
	switch {
	case err == nil:
		if len(existing) != SecretSize {
			return nil, fmt.Errorf("实例密钥长度异常：%d", len(existing))
		}
		return existing, nil
	case !errors.Is(err, sql.ErrNoRows):
		return nil, fmt.Errorf("读取实例密钥失败: %w", err)
	}

	// 密钥不存在：生成后写入。
	//
	// 随机源由装配层注入：实例密钥是 HMAC 的密钥，属于密码学用途，
	// 必须走 cryptosvc（AGENTS.md §4.15），不能用标准库 crypto/rand。
	secret, err := s.randomBytes(SecretSize)
	if err != nil {
		return nil, fmt.Errorf("生成实例密钥失败: %w", err)
	}
	if _, err := s.db.ExecContext(ctx,
		"INSERT OR IGNORE INTO stats_secret (id, secret) VALUES (1, ?)", secret); err != nil {
		return nil, fmt.Errorf("写入实例密钥失败: %w", err)
	}

	// 读取一次：以数据库中的实际值为准（并发首次访问时可能已有别的写入者）。
	var stored []byte
	if err := s.db.QueryRowContext(ctx, "SELECT secret FROM stats_secret WHERE id = 1").Scan(&stored); err != nil {
		return nil, fmt.Errorf("读取实例密钥失败: %w", err)
	}
	return stored, nil
}

// secretMu 串行化密钥的首次创建。
var secretMu sync.Mutex
