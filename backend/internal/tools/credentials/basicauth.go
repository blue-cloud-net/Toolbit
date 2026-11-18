package credentials

import (
	"context"
	"encoding/base64"
	"strings"
	"unicode"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// basic-auth 的操作。
const (
	// BasicAuthEncode 表示「生成凭据」。
	BasicAuthEncode = "encode"
	// BasicAuthDecode 表示「解析请求头」。
	BasicAuthDecode = "decode"
)

// basic-auth 的长度边界。
const (
	// MaxBasicAuthUsernameLength 是用户名的长度上限。
	MaxBasicAuthUsernameLength = 256
	// MaxBasicAuthPasswordLength 是口令的长度上限。
	MaxBasicAuthPasswordLength = 1024
	// MaxBasicAuthHeaderLength 是请求头的长度上限。
	MaxBasicAuthHeaderLength = 4096
)

// BasicAuthOperations 返回受支持的操作（顺序稳定）。
func BasicAuthOperations() []string {
	return []string{BasicAuthEncode, BasicAuthDecode}
}

// BasicAuthRequest 是 HTTP Basic 凭据工具的请求。
//
// 生成用 `username` + `password`；解析用 `header`。
type BasicAuthRequest struct {
	// Operation 是操作：encode | decode；默认 encode。
	Operation string `json:"operation"`
	// Username 是用户名；encode 时必填。
	Username string `json:"username"`
	// Password 是口令；encode 时可为空（RFC 7617 允许空口令）。
	Password string `json:"password"`
	// Header 是待解析的请求头；decode 时必填。
	Header string `json:"header"`
}

// BasicAuthResult 是 HTTP Basic 凭据工具的响应。
type BasicAuthResult struct {
	// Operation 是实际执行的操作。
	Operation string `json:"operation"`
	// Header 是完整的 Authorization 头值（encode 时生成，decode 时回显）。
	Header string `json:"header"`
	// Encoded 是 Base64 载荷（不含 `Basic ` 前缀）。
	Encoded string `json:"encoded"`
	// Username 是用户名。
	Username string `json:"username"`
	// Password 是口令。
	Password string `json:"password"`
	// Charset 是凭据的字符集约定；本工具固定 UTF-8。
	Charset string `json:"charset"`
	// NonASCII 表示凭据中含非 ASCII 字符。
	NonASCII bool `json:"nonAscii"`
}

// Validate 做字段级校验。
func (r *BasicAuthRequest) Validate() error {
	if r.Operation == "" {
		r.Operation = BasicAuthEncode
	}
	if !containsString(BasicAuthOperations(), r.Operation) {
		return tools.InvalidField("operation", BasicAuthOperations(), r.Operation)
	}

	switch r.Operation {
	case BasicAuthEncode:
		if r.Username == "" {
			return tools.MissingField("username")
		}
		if len(r.Username) > MaxBasicAuthUsernameLength {
			return tools.InvalidField("username",
				[]int{0, MaxBasicAuthUsernameLength}, len(r.Username))
		}
		if len(r.Password) > MaxBasicAuthPasswordLength {
			return tools.InvalidField("password",
				[]int{0, MaxBasicAuthPasswordLength}, len(r.Password))
		}
		// RFC 7617：user-id **不得**包含冒号。
		//
		// 错误参数**不回显**用户名原文（AGENTS.md §4.5）。
		if strings.ContainsRune(r.Username, ':') {
			return tools.InvalidField("username", "no colon", "colon present")
		}
		if err := rejectControlChars("username", r.Username); err != nil {
			return err
		}
		// 口令**允许**冒号，但同样不允许控制字符。
		if err := rejectControlChars("password", r.Password); err != nil {
			return err
		}
	case BasicAuthDecode:
		if r.Header == "" {
			return tools.MissingField("header")
		}
		if len(r.Header) > MaxBasicAuthHeaderLength {
			return tools.InvalidField("header",
				[]int{0, MaxBasicAuthHeaderLength}, len(r.Header))
		}
	}
	return nil
}

// BasicAuth 生成或解析 HTTP Basic 凭据。
//
// 本工具只做 **RFC 7617 的表示层转换**：Base64 编码**不是加密**，
// 它既不发起请求，也不连接任何目标服务。
func BasicAuth(_ context.Context, req *BasicAuthRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	if req.Operation == BasicAuthDecode {
		return decodeBasicAuth(req.Header)
	}

	// user-id 与 password 以**第一个**冒号分隔：口令里的冒号原样保留。
	payload := req.Username + ":" + req.Password
	encoded := base64.StdEncoding.EncodeToString([]byte(payload))

	result := BasicAuthResult{
		Operation: BasicAuthEncode,
		Header:    "Basic " + encoded,
		Encoded:   encoded,
		Username:  req.Username,
		Password:  req.Password,
		Charset:   "UTF-8",
		NonASCII:  hasNonASCII(payload),
	}
	return tools.Result{Data: result}, nil
}

// decodeBasicAuth 解析 Authorization 头。
func decodeBasicAuth(header string) (tools.Result, error) {
	trimmed := trimAll(header)
	lower := strings.ToLower(trimmed)
	if !strings.HasPrefix(lower, "basic ") {
		// **不回显**请求头原文：它就是凭据本身。
		return tools.Result{}, tools.InvalidField("header", "Basic <base64>", "missing prefix")
	}
	payload := strings.TrimSpace(trimmed[len("basic "):])
	if payload == "" {
		return tools.Result{}, tools.MissingField("header")
	}

	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		// 兼容无填充写法。
		raw, err = base64.RawStdEncoding.DecodeString(strings.TrimRight(payload, "="))
		if err != nil {
			return tools.Result{}, toolerr.Newf(toolerr.CodeInvalidBase64, map[string]any{
				"reason": "invalid base64 payload",
			})
		}
	}

	decoded := string(raw)
	idx := strings.Index(decoded, ":")
	if idx < 0 {
		// **不回显**请求头原文：它就是凭据本身。
		return tools.Result{}, tools.InvalidField(
			"header", "Basic <base64 of user:password>", "missing separator")
	}
	username := decoded[:idx]
	password := decoded[idx+1:]

	// 解出的凭据里出现控制字符说明它不是合法的 Authorization 载荷。
	if err := rejectControlChars("username", username); err != nil {
		return tools.Result{}, err
	}
	if err := rejectControlChars("password", password); err != nil {
		return tools.Result{}, err
	}

	result := BasicAuthResult{
		Operation: BasicAuthDecode,
		Header:    "Basic " + base64.StdEncoding.EncodeToString(raw),
		Encoded:   base64.StdEncoding.EncodeToString(raw),
		Username:  username,
		Password:  password,
		Charset:   "UTF-8",
		NonASCII:  hasNonASCII(decoded),
	}
	return tools.Result{Data: result}, nil
}

// rejectControlChars 拒绝字符串中的控制字符。
func rejectControlChars(field, value string) error {
	for _, r := range value {
		if r == '\t' {
			continue
		}
		if unicode.IsControl(r) {
			return tools.InvalidField(field, "no control characters", "control character")
		}
	}
	return nil
}

// hasNonASCII 报告字符串中是否含有非 ASCII 字符。
func hasNonASCII(s string) bool {
	for _, r := range s {
		if r > unicode.MaxASCII {
			return true
		}
	}
	return false
}
