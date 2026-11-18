package credentials

import (
	"context"
	"strings"

	"github.com/blue-cloud-net/Toolbit/backend/internal/codecsvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/cryptosvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// random-secret 的参数边界。
const (
	// MinSecretBytes 是单份随机材料的最小字节数。
	MinSecretBytes = 1
	// MaxSecretBytes 是单份随机材料的最大字节数。
	MaxSecretBytes = 512
	// MaxSecretCount 是单次生成的最大份数。
	MaxSecretCount = 64
	// MaxSecretTotalBytes 是单次生成的总字节数上限。
	MaxSecretTotalBytes = 8192
	// MaxSecretSeparatorLength 是多份结果之间分隔符的长度上限。
	MaxSecretSeparatorLength = 8
)

// random-secret 的默认参数。
const (
	// DefaultSecretBytes 是默认的单份字节数。
	DefaultSecretBytes = 32
	// DefaultSecretCount 是默认的生成份数。
	DefaultSecretCount = 1
)

// random-secret 的用途标签。
//
// 用途**只作提示**：它不改变生成过程，也不代表任何服务商的令牌已在
// 对应平台生效。
const (
	// SecretPurposeAPIKey 表示「用作 API 密钥」。
	SecretPurposeAPIKey = "api_key"
	// SecretPurposeNonce 表示「用作一次性随机数」。
	SecretPurposeNonce = "nonce"
	// SecretPurposeSession 表示「用作会话密钥」。
	SecretPurposeSession = "session_secret"
	// SecretPurposeCustom 表示「未指定用途」。
	SecretPurposeCustom = "custom"
)

// SecretPurposes 返回受支持的用途标签（顺序稳定）。
func SecretPurposes() []string {
	return []string{
		SecretPurposeAPIKey,
		SecretPurposeNonce,
		SecretPurposeSession,
		SecretPurposeCustom,
	}
}

// RandomSecretRequest 是随机密钥与令牌生成工具的请求。
type RandomSecretRequest struct {
	// Bytes 是每份随机材料的字节数；默认 32。
	Bytes int `json:"bytes"`
	// Count 是生成份数；默认 1。
	Count int `json:"count"`
	// Encoding 是输出编码：hex | base64 | base64url；默认 base64。
	Encoding string `json:"encoding"`
	// Separator 是多份结果之间的分隔符；留空用换行。
	Separator string `json:"separator"`
	// Purpose 是用途标签；默认 custom。
	Purpose string `json:"purpose"`
}

// RandomSecretResult 是随机密钥与令牌生成工具的响应。
type RandomSecretResult struct {
	// Secrets 是生成的随机材料列表。
	Secrets []string `json:"secrets"`
	// Text 是按 Separator 拼接后的单份文本；便于直接复制或下载。
	Text string `json:"text"`
	// Separator 是实际使用的拼接分隔符；缺省为换行。
	Separator string `json:"separator"`
	// Bytes 是每份材料的字节数。
	Bytes int `json:"bytes"`
	// Count 是生成份数。
	Count int `json:"count"`
	// Encoding 是实际使用的输出编码。
	Encoding string `json:"encoding"`
	// EntropyBits 是**单份**材料的位数（字节数 × 8）。
	EntropyBits int `json:"entropyBits"`
	// EncodedLength 是**单份**材料编码后的字符数。
	EncodedLength int `json:"encodedLength"`
	// Purpose 是用途标签。
	Purpose string `json:"purpose"`
}

// Validate 做字段级校验。
func (r *RandomSecretRequest) Validate() error {
	if r.Bytes == 0 {
		r.Bytes = DefaultSecretBytes
	}
	if r.Count == 0 {
		r.Count = DefaultSecretCount
	}
	if r.Bytes < MinSecretBytes || r.Bytes > MaxSecretBytes {
		return tools.InvalidField("bytes", []int{MinSecretBytes, MaxSecretBytes}, r.Bytes)
	}
	if r.Count < 1 || r.Count > MaxSecretCount {
		return tools.InvalidField("count", []int{1, MaxSecretCount}, r.Count)
	}
	if r.Bytes*r.Count > MaxSecretTotalBytes {
		return tools.InvalidField("bytes", MaxSecretTotalBytes, r.Bytes*r.Count)
	}
	if len(r.Separator) > MaxSecretSeparatorLength {
		return tools.InvalidField("separator",
			[]int{0, MaxSecretSeparatorLength}, len(r.Separator))
	}
	if r.Purpose == "" {
		r.Purpose = SecretPurposeCustom
	}
	if !containsString(SecretPurposes(), r.Purpose) {
		return tools.InvalidField("purpose", SecretPurposes(), r.Purpose)
	}
	if r.Encoding == "" {
		r.Encoding = codecsvc.EncodingBase64
	}
	normalized, err := codecsvc.Normalize(r.Encoding)
	if err != nil {
		return tools.InvalidField("encoding", randomSecretEncodings(), r.Encoding)
	}
	if normalized == codecsvc.EncodingUTF8 {
		return tools.InvalidField("encoding", randomSecretEncodings(), r.Encoding)
	}
	r.Encoding = normalized
	return nil
}

// RandomSecret 生成随机密钥与令牌。
//
// 随机源是 Tongsuo 的 CSPRNG（cryptosvc.RandomBytes）。
// 本工具**只**做字节生成与表示层编码，不承诺材料已在任何第三方服务生效。
func RandomSecret(_ context.Context, req *RandomSecretRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	secrets := make([]string, 0, req.Count)
	for i := 0; i < req.Count; i++ {
		raw, err := cryptosvc.RandomBytes(req.Bytes)
		if err != nil {
			return tools.Result{}, err
		}
		encoded, err := codecsvc.Encode(raw, req.Encoding)
		if err != nil {
			return tools.Result{}, err
		}
		secrets = append(secrets, encoded)
	}

	separator := req.Separator
	if separator == "" {
		separator = "\n"
	}

	result := RandomSecretResult{
		Secrets:       secrets,
		Text:          strings.Join(secrets, separator),
		Separator:     separator,
		Bytes:         req.Bytes,
		Count:         req.Count,
		Encoding:      req.Encoding,
		EntropyBits:   req.Bytes * 8,
		EncodedLength: encodedLength(req.Bytes, req.Encoding),
		Purpose:       req.Purpose,
	}
	return tools.Result{Data: result}, nil
}

// encodedLength 返回 n 字节按指定编码后的字符数。
//
// 它**不**含分隔符：编码后的长度只取决于字节数与编码方式。
func encodedLength(n int, encoding string) int {
	switch encoding {
	case codecsvc.EncodingHex:
		return n * 2
	case codecsvc.EncodingBase64, codecsvc.EncodingBase64URL:
		return ((n + 2) / 3) * 4
	default:
		return n
	}
}

// randomSecretEncodings 返回本工具支持的输出编码（顺序稳定）。
func randomSecretEncodings() []string {
	return []string{
		codecsvc.EncodingHex,
		codecsvc.EncodingBase64,
		codecsvc.EncodingBase64URL,
	}
}

// containsString 报告列表中是否含有该字符串。
func containsString(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

// trimAll 去除字符串首尾的空白字符。
func trimAll(s string) string {
	return strings.TrimSpace(s)
}
