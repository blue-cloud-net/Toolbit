package text

import (
	"context"
	"strings"

	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// RegexValidateRequest 是 regex-validate 工具的请求。
type RegexValidateRequest struct {
	// Pattern 是待校验的正则表达式。
	Pattern string `json:"pattern"`
	// Flags 是标志名列表。
	Flags []string `json:"flags"`
}

// RegexSuggestion 是一条改进建议。
//
// 只回**稳定码与优先级**：说明文案由前端 i18n 组装，
// 后端不拼中文，也不回显表达式片段。
type RegexSuggestion struct {
	// Code 是建议标识（稳定码）。
	Code string `json:"code"`
	// Priority 是优先级：high / medium / low。
	Priority string `json:"priority"`
}

// RegexSuggestion 稳定码。
const (
	// RegexSuggestionUnbalancedParen 括号不配对。
	RegexSuggestionUnbalancedParen = "unbalancedParen"
	// RegexSuggestionUnbalancedBracket 方括号不配对。
	RegexSuggestionUnbalancedBracket = "unbalancedBracket"
	// RegexSuggestionUnbalancedBrace 花括号不配对。
	RegexSuggestionUnbalancedBrace = "unbalancedBrace"
	// RegexSuggestionDoubleQuantifier 量词连续出现。
	RegexSuggestionDoubleQuantifier = "doubleQuantifier"
	// RegexSuggestionUnusedCapture 分组未用于捕获。
	RegexSuggestionUnusedCapture = "unusedCapture"
	// RegexSuggestionGreedyRepeat 连续贪婪重复。
	RegexSuggestionGreedyRepeat = "greedyRepeat"
	// RegexSuggestionLongPattern 表达式过长。
	RegexSuggestionLongPattern = "longPattern"
)

// RegexValidateResult 是 regex-validate 工具的响应。
type RegexValidateResult struct {
	// Valid 是否是合法表达式。
	Valid bool `json:"valid"`
	// Dialect 是正则方言；本工具固定为 RE2。
	Dialect string `json:"dialect"`
	// Flags 是实际生效的标志。
	Flags []string `json:"flags"`
	// Error 是语法错误；合法时为 null。
	Error *RegexError `json:"error"`
	// Suggestions 是改进建议。
	Suggestions []RegexSuggestion `json:"suggestions"`
	// CaptureGroups 是捕获组数量。
	CaptureGroups int `json:"captureGroups"`
}

// RegexValidate 校验正则表达式的语法。
//
// 本工具**只校验不匹配**：不接收待匹配文本，因此不存在超时的可能。
func RegexValidate(_ context.Context, req *RegexValidateRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	flags, err := resolveRegexFlags(req.Flags)
	if err != nil {
		return tools.Result{}, err
	}

	expr, reErr := compileRegex(req.Pattern, flags)
	if reErr != nil {
		return tools.Result{Data: RegexValidateResult{
			Valid:         false,
			Dialect:       RegexDialect,
			Flags:         flags,
			Error:         reErr,
			Suggestions:   suggestRegexFix(req.Pattern),
			CaptureGroups: 0,
		}}, nil
	}

	// 捕获组数量直接读编译结果：扩展模式预处理只删空白与注释，
	// 不改变分组结构。
	captureGroups := expr.NumSubexp()

	return tools.Result{Data: RegexValidateResult{
		Valid:         true,
		Dialect:       RegexDialect,
		Flags:         flags,
		Error:         nil,
		Suggestions:   suggestRegexImprovements(req.Pattern, captureGroups),
		CaptureGroups: captureGroups,
	}}, nil
}

// resolveRegexFlags 校验并归一化标志列表。
func resolveRegexFlags(flags []string) ([]string, error) {
	supported := RegexFlags()
	seen := map[string]bool{}
	out := []string{}
	for _, flag := range flags {
		flag = strings.TrimSpace(flag)
		if flag == "" {
			continue
		}
		normalized := strings.ToLower(flag)
		if !containsString(supported, normalized) {
			return nil, tools.InvalidField("flags", supported, normalized)
		}
		if seen[normalized] {
			continue
		}
		seen[normalized] = true
		out = append(out, normalized)
	}
	return out, nil
}

// containsString 判断切片是否包含某值。
func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

// suggestRegexFix 在表达式非法时给出修复方向。
func suggestRegexFix(pattern string) []RegexSuggestion {
	suggestions := []RegexSuggestion{}

	if strings.Count(pattern, "(") != strings.Count(pattern, ")") {
		suggestions = append(suggestions, RegexSuggestion{
			Code:     RegexSuggestionUnbalancedParen,
			Priority: "high",
		})
	}
	if strings.Count(pattern, "[") != strings.Count(pattern, "]") {
		suggestions = append(suggestions, RegexSuggestion{
			Code:     RegexSuggestionUnbalancedBracket,
			Priority: "high",
		})
	}
	if strings.Count(pattern, "{") != strings.Count(pattern, "}") {
		suggestions = append(suggestions, RegexSuggestion{
			Code:     RegexSuggestionUnbalancedBrace,
			Priority: "high",
		})
	}
	if strings.Contains(pattern, "**") {
		suggestions = append(suggestions, RegexSuggestion{
			Code:     RegexSuggestionDoubleQuantifier,
			Priority: "high",
		})
	}
	return suggestions
}

// suggestRegexImprovements 在表达式合法时给出改进建议。
func suggestRegexImprovements(pattern string, captureGroups int) []RegexSuggestion {
	suggestions := []RegexSuggestion{}

	if captureGroups == 0 && strings.Contains(pattern, "()") {
		suggestions = append(suggestions, RegexSuggestion{
			Code:     RegexSuggestionUnusedCapture,
			Priority: "low",
		})
	}
	if strings.Contains(pattern, ".*.*") {
		suggestions = append(suggestions, RegexSuggestion{
			Code:     RegexSuggestionGreedyRepeat,
			Priority: "medium",
		})
	}
	if len(pattern) > 1000 {
		suggestions = append(suggestions, RegexSuggestion{
			Code:     RegexSuggestionLongPattern,
			Priority: "low",
		})
	}
	return suggestions
}

// Validate 做字段级校验。
func (r *RegexValidateRequest) Validate() error {
	if strings.TrimSpace(r.Pattern) == "" {
		return tools.MissingField("pattern")
	}
	if len(r.Pattern) > maxRegexPatternBytes {
		return tools.InvalidField("pattern", []int{0, maxRegexPatternBytes}, len(r.Pattern))
	}
	return nil
}
