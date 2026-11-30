package encoding

import (
	"context"
	"math/big"
	"strconv"
	"strings"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// 进制取值范围。
const (
	// MinBase 是支持的最小进制（二进制）。
	MinBase = 2
	// MaxBase 是支持的最大进制（三十六进制）。
	MaxBase = 36
)

// NumberBaseRequest 是 number-base 工具的请求。
type NumberBaseRequest struct {
	// Value 是待转换的值（字符串，支持大整数）。
	Value string `json:"value"`
	// From 是源进制（2–36）。
	From int `json:"from"`
	// To 是目标进制（2–36）。
	To int `json:"to"`
	// Prefix 是否加进制前缀（0x / 0o / 0b）。
	Prefix bool `json:"prefix"`
}

// NumberBaseResult 是 number-base 工具的响应。
type NumberBaseResult struct {
	// Result 是转换结果。
	Result string `json:"result"`
	// From 是源进制。
	From int `json:"from"`
	// To 是目标进制。
	To int `json:"to"`
}

// Validate 做字段级校验。
func (r *NumberBaseRequest) Validate() error {
	if strings.TrimSpace(r.Value) == "" {
		return tools.MissingField("value")
	}
	if r.From < MinBase || r.From > MaxBase {
		return tools.InvalidField("from", "2..36", r.From)
	}
	if r.To < MinBase || r.To > MaxBase {
		return tools.InvalidField("to", "2..36", r.To)
	}
	return nil
}

// NumberBase 执行进制转换。
//
// 使用任意精度整数，**不**受 64 位限制。
func NumberBase(_ context.Context, req *NumberBaseRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	text := strings.TrimSpace(req.Value)
	sign := ""
	if strings.HasPrefix(text, "-") || strings.HasPrefix(text, "+") {
		sign, text = text[:1], text[1:]
	}
	if prefix := basePrefix(req.From); prefix != "" && strings.HasPrefix(strings.ToLower(text), prefix) {
		text = text[len(prefix):]
	}
	value, ok := new(big.Int).SetString(text, req.From)
	if !ok || strings.HasPrefix(text, "-") || strings.HasPrefix(text, "+") {
		return tools.Result{}, toolerr.Newf(toolerr.CodeInvalidField, map[string]any{
			"field": "value", "expected": "base " + strconv.Itoa(req.From),
		})
	}

	out := value.Text(req.To)
	if req.Prefix {
		out = basePrefix(req.To) + out
	}
	if sign == "-" {
		out = "-" + out
	}

	return tools.Result{Data: NumberBaseResult{
		Result: out,
		From:   req.From,
		To:     req.To,
	}}, nil
}

// basePrefix returns the conventional prefix for bases 2, 8 and 16.
func basePrefix(base int) string {
	switch base {
	case 2:
		return "0b"
	case 8:
		return "0o"
	case 16:
		return "0x"
	default:
		return ""
	}
}
