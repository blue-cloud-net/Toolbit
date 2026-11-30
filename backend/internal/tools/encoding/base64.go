// Package encoding 实现编码类工具。
//
// 本包**不**实现算法，只做「解码输入 → 校验字段 → 调用服务 → 编码 DTO」。
package encoding

import (
	"context"
	"encoding/base64"
	"strings"
	"unicode/utf8"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// Base64 操作类型。
const (
	// Base64Encode 把输入编码为 Base64。
	Base64Encode = "encode"
	// Base64Decode 把 Base64 解码为原始数据。
	Base64Decode = "decode"
	// Base64Convert 在标准 Base64 与 URL 安全 Base64 之间互转。
	Base64Convert = "convert"
)

// Base64 变体。
const (
	// Base64VariantStandard 使用标准字符集（+/）。
	Base64VariantStandard = "standard"
	// Base64VariantURL 使用 URL 安全字符集（-_）。
	Base64VariantURL = "url"
	// Base64VariantAuto 自动识别输入变体；仅 convert 可用。
	Base64VariantAuto = "auto"
)

// Base64 支持的输入编码。
const (
	// EncodingUTF8 表示输入是 UTF-8 文本。
	EncodingUTF8 = "utf8"
	// EncodingHex 表示输入是十六进制串。
	EncodingHex = "hex"
)

// Base64Request 是 base64 工具的请求。
type Base64Request struct {
	// Operation 是 encode 或 decode。
	Operation string `json:"operation"`
	// Input 是待处理内容。
	Input ByteInput `json:"input"`
	// Variant 是 standard 或 url；默认 standard。
	Variant string `json:"variant"`
	// Padding 是否保留 = 填充；默认 true。
	Padding *bool `json:"padding"`
	// OutputEncoding 是输出编码；解码时默认 utf8。
	OutputEncoding string `json:"outputEncoding"`
	// TargetVariant 是 convert 的输出变体；缺省为 url。
	TargetVariant string `json:"targetVariant"`
}

// ByteInput 是字节输入。
//
// data 始终是字符串，字节序列由 encoding 解释。
//
// 复用 `tools.Bytes`（跨分类共享的通用输入类型）；
// 本包只允许 utf8 与 hex 两种编码，由 `Validate` 把关。
type ByteInput = tools.Bytes

// Base64Result 是 base64 工具的响应。
type Base64Result struct {
	// Output 是结果文本。
	Output string `json:"output"`
	// Encoding 是输出编码。
	Encoding string `json:"encoding"`
	// Binary 为真表示结果不是合法 UTF-8 文本。
	//
	// 此时 Output 里的非法字节已被替换为 U+FFFD（仅供展示），
	// 原始字节要靠 BinaryBase64 取回。
	Binary bool `json:"binary"`
	// BinaryBase64 是原始字节的 Base64；仅 binary 为真时出现。
	BinaryBase64 string `json:"binaryBase64,omitempty"`
	// Support 是逐项支持说明。
	Support SupportReport `json:"support"`
}

// Validate 做字段级校验。
func (r *Base64Request) Validate() error {
	switch r.Operation {
	case Base64Encode, Base64Decode, Base64Convert:
	default:
		return tools.InvalidField("operation",
			[]string{Base64Encode, Base64Decode, Base64Convert}, r.Operation)
	}

	switch r.Input.Encoding {
	case "", EncodingUTF8, EncodingHex:
	default:
		return tools.InvalidField("input.encoding", []string{EncodingUTF8, EncodingHex}, r.Input.Encoding)
	}

	if r.Operation == Base64Convert {
		return r.validateConvert()
	}

	switch r.Variant {
	case "", Base64VariantStandard, Base64VariantURL:
	default:
		return tools.InvalidField("variant", []string{Base64VariantStandard, Base64VariantURL}, r.Variant)
	}

	switch r.OutputEncoding {
	case "", EncodingUTF8, EncodingHex, "base64", "base64url":
	default:
		return tools.InvalidField("outputEncoding",
			[]string{EncodingUTF8, EncodingHex, "base64", "base64url"}, r.OutputEncoding)
	}

	return nil
}

// validateConvert 校验 convert 专用的字段。
//
// convert 的输入是 **Base64 文本**本身，故传输编码只能是 utf8；
// `variant` 描述输入变体（可自动识别），`targetVariant` 描述输出变体。
func (r *Base64Request) validateConvert() error {
	switch r.Variant {
	case "", Base64VariantAuto, Base64VariantStandard, Base64VariantURL:
	default:
		return tools.InvalidField("variant",
			[]string{Base64VariantAuto, Base64VariantStandard, Base64VariantURL}, r.Variant)
	}

	switch r.TargetVariant {
	case "", Base64VariantStandard, Base64VariantURL:
	default:
		return tools.InvalidField("targetVariant",
			[]string{Base64VariantStandard, Base64VariantURL}, r.TargetVariant)
	}

	if r.Input.Encoding != "" && r.Input.Encoding != EncodingUTF8 {
		return tools.InvalidField("input.encoding", []string{EncodingUTF8}, r.Input.Encoding)
	}

	return nil
}

// targetVariant 返回输出变体；缺省为 url。
func (r *Base64Request) targetVariant() string {
	if r.TargetVariant == "" {
		return Base64VariantURL
	}
	return r.TargetVariant
}

// variant 返回输入变体；缺省为 standard。
func (r *Base64Request) variant() string {
	if r.Variant == "" {
		return Base64VariantStandard
	}
	return r.Variant
}

// outputEncoding 返回输出编码；缺省为 utf8。
func (r *Base64Request) outputEncoding() string {
	if r.OutputEncoding == "" {
		return EncodingUTF8
	}
	return r.OutputEncoding
}

// padding 返回是否保留填充；缺省为 true。
func (r *Base64Request) padding() bool {
	if r.Padding == nil {
		return true
	}
	return *r.Padding
}

// Base64 执行 Base64 编解码。
func Base64(_ context.Context, req *Base64Request) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	raw, err := decodeInput(req.Input)
	if err != nil {
		return tools.Result{}, err
	}

	switch req.Operation {
	case Base64Encode:
		out, enc := encodeBase64(raw, req.Variant, req.Padding)
		return tools.Result{Data: Base64Result{
			Output:   out,
			Encoding: enc,
			Support:  base64Support(req),
		}}, nil
	case Base64Decode:
		decoded, err := decodeBase64(raw, req.Variant, req.outputEncoding())
		if err != nil {
			return tools.Result{}, err
		}
		return tools.Result{Data: decoded.result(req)}, nil
	case Base64Convert:
		out, enc, err := convertBase64(raw, req.Variant, req.targetVariant(), req.Padding)
		if err != nil {
			return tools.Result{}, err
		}
		return tools.Result{Data: Base64Result{
			Output:   out,
			Encoding: enc,
			Support:  base64Support(req),
		}}, nil
	default:
		return tools.Result{}, tools.InvalidField("operation",
			[]string{Base64Encode, Base64Decode, Base64Convert}, req.Operation)
	}
}

// decodeInput 把请求输入解释为字节序列。
func decodeInput(in ByteInput) ([]byte, error) {
	switch in.Encoding {
	case EncodingHex:
		raw, err := hexDecode(in.Data)
		if err != nil {
			return nil, err
		}
		return raw, nil
	default:
		return []byte(in.Data), nil
	}
}

// encodeBase64 把字节序列编码为 Base64。
func encodeBase64(raw []byte, variant string, padding *bool) (string, string) {
	enc := base64.StdEncoding
	name := "base64"
	if variant == Base64VariantURL {
		enc = base64.URLEncoding
		name = "base64url"
	}
	if padding != nil && !*padding {
		enc = enc.WithPadding(base64.NoPadding)
	}
	return enc.EncodeToString(raw), name
}

// decodedBase64 是一次 Base64 解码的结果。
type decodedBase64 struct {
	// output 是按输出编码呈现的文本。
	output string
	// encoding 是输出编码。
	encoding string
	// bytes 是解码出的原始字节。
	bytes []byte
}

// result 把解码结果整理成响应数据。
//
// 输出编码是 utf8 且原始字节**不是合法 UTF-8** 时，
// 结果不是文本：文本视图里的非法字节会被替换成 U+FFFD，
// 原始字节改由 binaryBase64 承载，下载时按原始字节落盘。
func (d decodedBase64) result(req *Base64Request) Base64Result {
	out := Base64Result{
		Output:   d.output,
		Encoding: d.encoding,
		Support:  base64Support(req),
	}

	if d.encoding != EncodingUTF8 || utf8.Valid(d.bytes) {
		return out
	}

	out.Binary = true
	out.BinaryBase64 = base64.StdEncoding.EncodeToString(d.bytes)
	out.Output = strings.ToValidUTF8(d.output, "\uFFFD")
	return out
}

// decodeBase64 把 Base64 文本解码为指定编码的输出。
//
// 解码时**忽略**换行、空白与填充：'=' 一律去掉后用无填充编码解析，
// 因此有填充与无填充的输入都能正确解码。
func decodeBase64(raw []byte, variant string, outputEncoding string) (decodedBase64, error) {
	text := stripWhitespace(string(raw))
	text = strings.TrimRight(text, "=")

	enc := base64.RawStdEncoding
	if variant == Base64VariantURL {
		enc = base64.RawURLEncoding
	}

	decoded, err := enc.DecodeString(text)
	if err != nil {
		return decodedBase64{}, toolerr.Newf(toolerr.CodeInvalidBase64, map[string]any{
			"reason": "invalid base64 input",
		})
	}

	switch outputEncoding {
	case EncodingHex:
		return decodedBase64{output: hexEncode(decoded), encoding: EncodingHex, bytes: decoded}, nil
	case "base64":
		return decodedBase64{
			output:   base64.StdEncoding.EncodeToString(decoded),
			encoding: "base64",
			bytes:    decoded,
		}, nil
	case "base64url":
		return decodedBase64{
			output:   base64.URLEncoding.EncodeToString(decoded),
			encoding: "base64url",
			bytes:    decoded,
		}, nil
	default:
		return decodedBase64{output: string(decoded), encoding: EncodingUTF8, bytes: decoded}, nil
	}
}

// convertBase64 在标准 Base64 与 URL 安全 Base64 之间互转。
//
// 输入按 variant 指定的变体解码（auto 时自动识别），
// 再按 target 指定的变体重新编码；padding 控制输出是否保留 `=` 填充。
//
// 解码时同样**忽略**换行、空白与填充。
func convertBase64(raw []byte, variant string, target string, padding *bool) (string, string, error) {
	text := strings.TrimRight(stripWhitespace(string(raw)), "=")

	if variant == "" || variant == Base64VariantAuto {
		detected, err := detectVariant(text)
		if err != nil {
			return "", "", err
		}
		variant = detected
	}

	enc := base64.RawStdEncoding
	if variant == Base64VariantURL {
		enc = base64.RawURLEncoding
	}

	decoded, err := enc.DecodeString(text)
	if err != nil {
		return "", "", toolerr.Newf(toolerr.CodeInvalidBase64, map[string]any{
			"reason": "invalid base64 input",
		})
	}

	out := base64.StdEncoding
	name := "base64"
	if target == Base64VariantURL {
		out = base64.URLEncoding
		name = "base64url"
	}
	if padding != nil && !*padding {
		out = out.WithPadding(base64.NoPadding)
	}

	return out.EncodeToString(decoded), name, nil
}

// detectVariant 按字符集自动识别 Base64 变体。
//
// 出现 `-` / `_` 判为 URL 安全变体，出现 `+` / `/` 判为标准变体；
// 两者都没出现时两种变体的解码结果一致，按标准处理。
//
// 同时出现两组字符说明输入本身不合法（两种字母表混用）。
func detectVariant(text string) (string, error) {
	hasURL := strings.ContainsAny(text, "-_")
	hasStd := strings.ContainsAny(text, "+/")
	switch {
	case hasURL && hasStd:
		return "", toolerr.Newf(toolerr.CodeInvalidBase64, map[string]any{
			"reason": "mixed standard and url-safe base64 alphabets",
		})
	case hasURL:
		return Base64VariantURL, nil
	default:
		return Base64VariantStandard, nil
	}
}

// stripWhitespace 去除空白字符。
func stripWhitespace(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case ' ', '\t', '\n', '\r':
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
