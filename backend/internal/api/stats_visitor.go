package api

import (
	"context"
	"encoding/hex"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/blue-cloud-net/Toolbit/backend/internal/cryptosvc"
)

// VisitorHeader 是客户端上报访客标识的请求头。
//
// 它的值是**浏览器本地生成的随机标识**（UUID），
// 服务端只把它哈希成伪匿名键后入库，原值不保留。
const VisitorHeader = "X-Visitor-Id"

// visitorIDPattern 是访客标识的合法格式。
//
// 只允许字母、数字、下划线与连字符，长度 1–64：
// 标识来自不可信输入，必须在入库前做**白名单**校验，
// 避免把任意字节当成标识使用。
var visitorIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// visitorHashBytes 是访客键与 IP 哈希的字节数。
//
// 取 16 字节（32 个十六进制字符）：足够区分访客，
// 又不会把哈希长度暴露成可用于追踪的稳定标识。
const visitorHashBytes = 16

// visitorKey 返回访客的伪匿名键。
//
// key = HMAC-SHA256(实例密钥, "visitor|" + 浏览器随机标识) 的前 16 字节。
//
// 浏览器随机标识的原值**不**入库、不入日志。
// 同一浏览器在同一实例内始终得到同一键，因此可算累计访客；
// 删除统计库（密钥随之变化）会让累计访客重置。
//
// 标识缺失或格式非法时返回空串，调用方应回退到 IPDayHash 去重。
func visitorKey(secret []byte, raw string) (string, error) {
	if raw == "" || !visitorIDPattern.MatchString(raw) {
		return "", nil
	}
	sum, err := cryptosvc.MAC("HMAC-SHA256", secret, []byte("visitor|"+raw))
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(sum[:visitorHashBytes]), nil
}

// ipDayHash 返回 IP 的日盐哈希。
//
// 日盐 = HMAC-SHA256(实例密钥, "toolbit-salt|" + 日期) 的前 16 字节。
// 哈希 = HMAC-SHA256(日盐, IP) 的前 16 字节。
//
// 盐**按日轮换**：同一 IP 在不同日期得到不同哈希，
// 因此跨日不可关联，也不能反推原始 IP。
func ipDayHash(secret []byte, ip, day string) (string, error) {
	salt, err := cryptosvc.MAC("HMAC-SHA256", secret, []byte("toolbit-salt|"+day))
	if err != nil {
		return "", err
	}
	sum, err := cryptosvc.MAC("HMAC-SHA256", salt[:visitorHashBytes], []byte(ip))
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(sum[:visitorHashBytes]), nil
}

// visitorIdentity 是一次调用对应的访客维度。
type visitorIdentity struct {
	// VisitorKey 是访客的伪匿名键；缺失时为空串。
	VisitorKey string
	// IPDayHash 是 IP 的日盐哈希。
	IPDayHash string
}

// resolveVisitor 解析本次调用的访客维度。
//
// 标识来自 `X-Visitor-Id` 请求头；IP 取自 `c.ClientIP()`。
// 两者都**不**原样入库：标识先哈希成访客键，IP 先哈希成日盐哈希。
//
// 统计库不可用时返回零值（访客维度缺失），**不**影响请求本身。
func (s *Server) resolveVisitor(ctx context.Context, c *gin.Context) visitorIdentity {
	if s.stats == nil {
		return visitorIdentity{}
	}
	secret, err := s.stats.Secret(ctx)
	if err != nil || len(secret) == 0 {
		return visitorIdentity{}
	}

	day := s.now().UTC().Format("2006-01-02")

	key, err := visitorKey(secret, c.GetHeader(VisitorHeader))
	if err != nil {
		key = ""
	}
	ipHash, err := ipDayHash(secret, c.ClientIP(), day)
	if err != nil {
		ipHash = ""
	}
	return visitorIdentity{VisitorKey: key, IPDayHash: ipHash}
}

// now 返回当前时间。
//
// 单独抽出便于测试注入。
func (s *Server) now() time.Time {
	return time.Now()
}
