package text

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// 正则生成器的结构化选项。
//
// 每项对应生成器参数区的一个字段；未勾选的项不出现在结果里。
const (
	// RegexPartPrefix 是固定前缀。
	RegexPartPrefix = "prefix"
	// RegexPartAnyChar 是任意字符。
	RegexPartAnyChar = "anyChar"
	// RegexPartDigits 是数字。
	RegexPartDigits = "digits"
	// RegexPartLetters 是字母。
	RegexPartLetters = "letters"
	// RegexPartWord 是单词字符。
	RegexPartWord = "word"
	// RegexPartSpace 是空白字符。
	RegexPartSpace = "space"
	// RegexPartUpper 是大写字母。
	RegexPartUpper = "upper"
	// RegexPartLower 是小写字母。
	RegexPartLower = "lower"
	// RegexPartChinese 是中文字符。
	RegexPartChinese = "chinese"
	// RegexPartHyphen 是连字符。
	RegexPartHyphen = "hyphen"
	// RegexPartDot 是点号。
	RegexPartDot = "dot"
	// RegexPartAt 是邮箱符号。
	RegexPartAt = "at"
	// RegexPartSlash 是斜杠。
	RegexPartSlash = "slash"
	// RegexPartSuffix 是固定后缀。
	RegexPartSuffix = "suffix"
)

// RegexPartMeaningCode 是「片段含义」说明的稳定码。
//
// 释义文案由前端按 `params.part` 组装，后端只回码。
const RegexPartMeaningCode = "partMeaning"

// RegexPart 返回受支持的生成部件（顺序稳定）。
func RegexPart() []string {
	return []string{
		RegexPartPrefix, RegexPartAnyChar, RegexPartDigits, RegexPartLetters,
		RegexPartWord, RegexPartSpace, RegexPartUpper, RegexPartLower,
		RegexPartChinese, RegexPartHyphen, RegexPartDot, RegexPartAt,
		RegexPartSlash, RegexPartSuffix,
	}
}

// RegexQuantifier 是量词。
type RegexQuantifier struct {
	// Min 是最小重复次数。
	Min int `json:"min"`
	// Max 是最大重复次数；-1 表示无上限。
	Max int `json:"max"`
}

// RegexBuildRequest 是 regex-build 工具的请求。
type RegexBuildRequest struct {
	// Parts 是启用的部件列表。
	Parts []string `json:"parts"`
	// Prefix 是固定前缀文本。
	Prefix string `json:"prefix"`
	// Suffix 是固定后缀文本。
	Suffix string `json:"suffix"`
	// Quantifier 是统一的量词设置；不填则不套量词。
	Quantifier *RegexQuantifier `json:"quantifier"`
	// Anchored 是否在首尾加锚点 ^ $。
	Anchored bool `json:"anchored"`
}

// RegexBuildResult 是 regex-build 工具的响应。
type RegexBuildResult struct {
	// Pattern 是生成的表达式。
	Pattern string `json:"pattern"`
	// Valid 是否是合法表达式；生成结果按 RE2 方言校验。
	Valid bool `json:"valid"`
	// Dialect 是正则方言，固定为 RE2。
	Dialect string `json:"dialect"`
	// DialectNotes 是方言差异说明（稳定码 + 参数）。
	DialectNotes []RegexDialectNote `json:"dialectNotes"`
	// Explanation 是逐段释义。
	Explanation []RegexPartExplain `json:"explanation"`
	// Error 是校验错误；合法时为 null。
	Error *RegexError `json:"error"`
	// CaptureGroups 是捕获组数量。
	CaptureGroups int `json:"captureGroups"`
}

// RegexPartExplain 是一段释义。
type RegexPartExplain struct {
	// Part 是部件标识。
	Part string `json:"part"`
	// Fragment 是对应的表达式片段。
	Fragment string `json:"fragment"`
	// Code 是含义说明的稳定码（固定为 partMeaning）。
	Code string `json:"code"`
	// Params 是说明参数（含 part）。
	Params map[string]any `json:"params,omitempty"`
}

// 部件到片段的映射。
var regexPartFragments = map[string]string{
	RegexPartAnyChar: ".",
	RegexPartDigits:  `\d`,
	RegexPartLetters: `[A-Za-z]`,
	RegexPartWord:    `\w`,
	RegexPartSpace:   `\s`,
	RegexPartUpper:   `[A-Z]`,
	RegexPartLower:   `[a-z]`,
	RegexPartChinese: `[\p{Han}]`,
	RegexPartHyphen:  `\-`,
	RegexPartDot:     `\.`,
	RegexPartAt:      `@`,
	RegexPartSlash:   `\/`,
}

// RegexBuild 由结构化选项拼装正则表达式。
//
// 生成是纯字符串拼装，不涉及密码学运算；产出结果仍按 RE2 方言校验，
// 非法组合即时报错。
func RegexBuild(_ context.Context, req *RegexBuildRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	explanation := []RegexPartExplain{}
	fragments := []string{}

	if req.Prefix != "" {
		fragment := regexp.QuoteMeta(req.Prefix)
		fragments = append(fragments, fragment)
		explanation = append(explanation, explainPart(RegexPartPrefix, fragment))
	}

	quantifier := ""
	if req.Quantifier != nil {
		quantifier = buildQuantifier(req.Quantifier)
	}

	for _, part := range req.Parts {
		fragment, ok := regexPartFragments[part]
		if !ok {
			continue
		}
		if part == RegexPartPrefix || part == RegexPartSuffix {
			continue
		}
		if quantifier != "" {
			fragment += quantifier
		}
		fragments = append(fragments, fragment)
		explanation = append(explanation, explainPart(part, fragment))
	}

	if req.Suffix != "" {
		fragment := regexp.QuoteMeta(req.Suffix)
		fragments = append(fragments, fragment)
		explanation = append(explanation, explainPart(RegexPartSuffix, fragment))
	}

	pattern := strings.Join(fragments, "")
	if req.Anchored && pattern != "" {
		pattern = "^" + pattern + "$"
	}

	result := RegexBuildResult{
		Pattern:      pattern,
		Valid:        true,
		Dialect:      RegexDialect,
		DialectNotes: regexDialectNotes(pattern, nil),
		Explanation:  explanation,
		Error:        nil,
	}
	if pattern == "" {
		result.Valid = false
		result.Error = emptyPatternError()
		return tools.Result{Data: result}, nil
	}

	expr, reErr := compileRegex(pattern, nil)
	if reErr != nil {
		result.Valid = false
		result.Error = reErr
		return tools.Result{Data: result}, nil
	}
	result.CaptureGroups = expr.NumSubexp()
	return tools.Result{Data: result}, nil
}

// explainPart 构造一段带稳定码的释义。
func explainPart(part, fragment string) RegexPartExplain {
	return RegexPartExplain{
		Part:     part,
		Fragment: fragment,
		Code:     RegexPartMeaningCode,
		Params:   map[string]any{"part": part},
	}
}

// buildQuantifier 把量词设置渲染成表达式后缀。
func buildQuantifier(q *RegexQuantifier) string {
	if q.Max < 0 {
		return "{" + strconv.Itoa(q.Min) + ",}"
	}
	if q.Min == q.Max {
		return "{" + strconv.Itoa(q.Min) + "}"
	}
	return "{" + strconv.Itoa(q.Min) + "," + strconv.Itoa(q.Max) + "}"
}

// Validate 做字段级校验。
func (r *RegexBuildRequest) Validate() error {
	supported := RegexPart()
	for _, part := range r.Parts {
		if !containsString(supported, part) {
			return tools.InvalidField("parts", supported, part)
		}
	}
	if len(r.Prefix) > 256 {
		return tools.InvalidField("prefix", []int{0, 256}, len(r.Prefix))
	}
	if len(r.Suffix) > 256 {
		return tools.InvalidField("suffix", []int{0, 256}, len(r.Suffix))
	}
	if r.Quantifier != nil {
		if r.Quantifier.Min < 0 || r.Quantifier.Min > 100 {
			return tools.InvalidField("quantifier.min", []int{0, 100}, r.Quantifier.Min)
		}
		if r.Quantifier.Max < -1 || r.Quantifier.Max > 100 {
			return tools.InvalidField("quantifier.max", []int{-1, 100}, r.Quantifier.Max)
		}
		if r.Quantifier.Max >= 0 && r.Quantifier.Min > r.Quantifier.Max {
			return tools.InvalidField("quantifier.min", []int{0, r.Quantifier.Max}, r.Quantifier.Min)
		}
	}
	return nil
}
