// Package text 实现文本类工具。
//
// 本包只做「解码输入 → 校验字段 → 计算 → 编码 DTO」。
package text

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// 正则标志。
const (
	// RegexFlagIgnoreCase 忽略大小写。
	RegexFlagIgnoreCase = "i"
	// RegexFlagMultiline 多行模式。
	RegexFlagMultiline = "m"
	// RegexFlagDotAll 让 `.` 匹配换行。
	RegexFlagDotAll = "s"
	// RegexFlagExtended 忽略空白与注释。
	RegexFlagExtended = "x"
)

// RegexFlags 返回受支持的正则标志（顺序稳定）。
func RegexFlags() []string {
	return []string{RegexFlagIgnoreCase, RegexFlagMultiline, RegexFlagDotAll, RegexFlagExtended}
}

// 测试用例的期望值。
const (
	// RegexExpectMatch 期望匹配到至少一处。
	RegexExpectMatch = "match"
	// RegexExpectNoMatch 期望完全匹配不到。
	RegexExpectNoMatch = "no-match"
)

// RegexExpectations 返回受支持的期望值（顺序稳定）。
func RegexExpectations() []string {
	return []string{RegexExpectMatch, RegexExpectNoMatch}
}

const (
	// maxRegexMatches 是匹配结果条数上限。
	//
	// 超过上限返回 TOO_MANY_ITEMS：正则在病态输入上可能匹配出
	// 数量爆炸的结果，全部返回会耗尽内存。
	maxRegexMatches = 1000
	// maxRegexTestCases 是正反例测试集的条数上限。
	//
	// 上限存在的意义不是性能，而是让参数区保持可读：
	// 一次几十条用例足以说明语义，再多就不是「测试集」而是数据集了。
	maxRegexTestCases = 50
	// maxRegexCaseInputBytes 是单条用例输入文本的字节上限。
	maxRegexCaseInputBytes = 16 * 1024
	// maxRegexCaseNameRunes 是单条用例名称的字符上限。
	maxRegexCaseNameRunes = 64
)

// RegexTestCase 是一条正反例测试用例。
type RegexTestCase struct {
	// Name 是用例名称（可选）。
	Name string `json:"name"`
	// Input 是待匹配文本。
	Input string `json:"input"`
	// Expect 是期望结果：match / no-match。
	Expect string `json:"expect"`
}

// RegexTestCaseResult 是一条用例的执行结果。
type RegexTestCaseResult struct {
	// Name 是用例名称。
	Name string `json:"name"`
	// Input 是用例输入。
	Input string `json:"input"`
	// Expect 是期望结果。
	Expect string `json:"expect"`
	// Matched 表示实际是否匹配到。
	Matched bool `json:"matched"`
	// Count 是实际匹配次数。
	Count int `json:"count"`
	// CountTruncated 为真表示计数被上限截断。
	CountTruncated bool `json:"countTruncated"`
	// Line 是第一处匹配所在行号；未匹配时为 0。
	Line int `json:"line"`
	// Column 是第一处匹配所在**字符**列号；未匹配时为 0。
	Column int `json:"column"`
	// Passed 表示实际结果是否符合期望。
	Passed bool `json:"passed"`
}

// RegexTesterRequest 是 regex-tester 工具的请求。
type RegexTesterRequest struct {
	// Pattern 是正则表达式。
	Pattern string `json:"pattern"`
	// Flags 是标志名列表。
	Flags []string `json:"flags"`
	// Input 是待匹配的文本。
	Input TextInput `json:"input"`
	// MaxMatches 是匹配条数上限；默认 1000。
	MaxMatches int `json:"maxMatches"`
	// GroupNames 是捕获组名称（按顺序对应第 1、2 … 组）。
	GroupNames []string `json:"groupNames"`
	// TestCases 是正反例测试集；不超过 50 条。
	TestCases []RegexTestCase `json:"testCases"`
}

// TextInput 是纯文本输入。
type TextInput struct {
	// Data 是文本内容。
	Data string `json:"data"`
}

// Text 返回文本内容。
func (t TextInput) Text() (string, error) {
	if t.Data == "" {
		return "", tools.MissingField("input.data")
	}
	return t.Data, nil
}

// Validate 校验文本输入。
func (t TextInput) Validate(field string) error {
	if t.Data == "" {
		return tools.MissingField(field + ".data")
	}
	return nil
}

// RegexMatch 是一条匹配。
type RegexMatch struct {
	// Index 是匹配在原文中的起始**字节**偏移（不是字符下标）。
	Index int `json:"index"`
	// Text 是匹配的文本。
	Text string `json:"text"`
	// Line 是匹配所在行号，从 1 开始。
	Line int `json:"line"`
	// Column 是匹配所在**字符**列号，从 1 开始。
	//
	// 按字符而不是字节计数：一个中文字符占 3 个字节，
	// 用字节列号会让编辑器里的光标位置对不上。
	Column int `json:"column"`
	// Groups 是捕获组内容；未参与匹配的组为空串。
	Groups []string `json:"groups"`
	// Names 是捕获组的命名（与 GroupNames 对应）。
	Names map[string]string `json:"names,omitempty"`
}

// RegexTesterResult 是 regex-tester 工具的响应。
type RegexTesterResult struct {
	// Pattern 是实际生效的表达式（含内联标志前缀）。
	Pattern string `json:"pattern"`
	// Dialect 是正则方言，固定为 RE2。
	Dialect string `json:"dialect"`
	// DialectNotes 是方言差异说明（稳定码 + 参数）。
	DialectNotes []RegexDialectNote `json:"dialectNotes"`
	// Literals 是各目标语言的字符串字面量。
	Literals []RegexLiteral `json:"literals"`
	// Valid 表示表达式能否编译；为假时其它结果字段为空。
	Valid bool `json:"valid"`
	// Error 是编译错误；合法时为 null。
	Error *RegexError `json:"error"`
	// Matches 是匹配列表。
	Matches []RegexMatch `json:"matches"`
	// Count 是匹配总数。
	Count int `json:"count"`
	// Truncated 为真表示结果被上限截断。
	Truncated bool `json:"truncated"`
	// Cases 是正反例执行结果。
	Cases []RegexTestCaseResult `json:"cases"`
	// Passed 是符合期望的用例数。
	Passed int `json:"passed"`
	// Failed 是不符合期望的用例数。
	Failed int `json:"failed"`
}

// RegexTester 测试正则表达式。
//
// 服务端使用 Go 的 RE2 语法：**线性时间**，不支持反向引用与前后向断言。
// 这类构造编译必然失败：若它出现在**方言清单**里，返回 200 + valid=false，
// 让前端把「为什么不行」讲清楚；其余语法错误仍返回 INVALID_REGEX。
func RegexTester(req *RegexTesterRequest) (RegexTesterResult, error) {
	if err := req.Validate(); err != nil {
		return RegexTesterResult{}, err
	}

	source, err := req.Input.Text()
	if err != nil {
		return RegexTesterResult{}, err
	}

	// 方言说明按**用户写的**表达式扫描：不依赖编译是否成功。
	notes := regexDialectNotes(req.Pattern, req.Flags)

	expr, reErr := compileRegex(req.Pattern, req.Flags)
	if reErr != nil {
		if !hasUnsupportedDialectNote(notes) {
			return RegexTesterResult{}, toolerr.Newf(toolerr.CodeInvalidRegex, map[string]any{
				"messageCode": reErr.MessageCode,
			})
		}
		return RegexTesterResult{
			Dialect:      RegexDialect,
			DialectNotes: notes,
			Literals:     regexLiterals(req.Pattern, req.Flags),
			Valid:        false,
			Error:        reErr,
			Matches:      []RegexMatch{},
			Cases:        []RegexTestCaseResult{},
		}, nil
	}

	limit := req.MaxMatches
	if limit <= 0 || limit > maxRegexMatches {
		limit = maxRegexMatches
	}

	matches := expr.FindAllStringSubmatchIndex(source, limit+1)
	truncated := len(matches) > limit
	if truncated {
		matches = matches[:limit]
	}

	out := make([]RegexMatch, 0, len(matches))
	for _, idx := range matches {
		groups := make([]string, 0, len(idx)/2-1)
		for i := 1; i*2 < len(idx); i++ {
			if idx[i*2] < 0 {
				groups = append(groups, "")
				continue
			}
			groups = append(groups, source[idx[i*2]:idx[i*2+1]])
		}

		line, column := lineColumn(source, idx[0])
		match := RegexMatch{
			Index:  idx[0],
			Text:   source[idx[0]:idx[1]],
			Line:   line,
			Column: column,
			Groups: groups,
		}

		if len(req.GroupNames) > 0 {
			match.Names = map[string]string{}
			for i, name := range req.GroupNames {
				if i < len(groups) {
					match.Names[name] = groups[i]
				}
			}
		}

		out = append(out, match)
	}

	cases, passed, failed := runRegexTestCases(expr, source, req.TestCases, limit)

	return RegexTesterResult{
		Pattern:      expr.String(),
		Dialect:      RegexDialect,
		DialectNotes: notes,
		Literals:     regexLiterals(req.Pattern, req.Flags),
		Valid:        true,
		Error:        nil,
		Matches:      out,
		Count:        len(out),
		Truncated:    truncated,
		Cases:        cases,
		Passed:       passed,
		Failed:       failed,
	}, nil
}

// runRegexTestCases 逐条执行用例并统计通过情况。
func runRegexTestCases(expr *regexp.Regexp, defaultInput string, cases []RegexTestCase, limit int) ([]RegexTestCaseResult, int, int) {
	out := make([]RegexTestCaseResult, 0, len(cases))
	passed, failed := 0, 0

	for _, testCase := range cases {
		input := testCase.Input
		if input == "" {
			input = defaultInput
		}

		// 只数个数：用例结果不需要匹配文本，避免为 50 条用例复制正文。
		matches := expr.FindAllStringIndex(input, limit+1)
		countTruncated := len(matches) > limit
		if countTruncated {
			matches = matches[:limit]
		}

		result := RegexTestCaseResult{
			Name:           testCase.Name,
			Input:          input,
			Expect:         testCase.Expect,
			Matched:        len(matches) > 0,
			Count:          len(matches),
			CountTruncated: countTruncated,
		}
		if len(matches) > 0 {
			result.Line, result.Column = lineColumn(input, matches[0][0])
		}

		expectedMatch := testCase.Expect == RegexExpectMatch
		result.Passed = expectedMatch == result.Matched
		if result.Passed {
			passed++
		} else {
			failed++
		}

		out = append(out, result)
	}
	return out, passed, failed
}

// Validate 做字段级校验。
func (r *RegexTesterRequest) Validate() error {
	if strings.TrimSpace(r.Pattern) == "" {
		return tools.MissingField("pattern")
	}
	if len(r.Pattern) > maxRegexPatternBytes {
		return tools.InvalidField("pattern", []int{0, maxRegexPatternBytes}, len(r.Pattern))
	}
	for _, flag := range r.Flags {
		if !isKnownFlag(flag) {
			return tools.InvalidField("flags", RegexFlags(), flag)
		}
	}
	if r.MaxMatches < 0 || r.MaxMatches > maxRegexMatches {
		return tools.InvalidField("maxMatches", []int{0, maxRegexMatches}, r.MaxMatches)
	}
	if len(r.TestCases) > maxRegexTestCases {
		return toolerr.Newf(toolerr.CodeTooManyItems, map[string]any{
			"field":  "testCases",
			"max":    maxRegexTestCases,
			"actual": len(r.TestCases),
		})
	}
	for i, testCase := range r.TestCases {
		if !containsString(RegexExpectations(), testCase.Expect) {
			return tools.InvalidField("testCases["+itoa(i)+"].expect", RegexExpectations(), testCase.Expect)
		}
		if len(testCase.Input) > maxRegexCaseInputBytes {
			return tools.InvalidField("testCases["+itoa(i)+"].input",
				[]int{0, maxRegexCaseInputBytes}, len(testCase.Input))
		}
		if utf8.RuneCountInString(testCase.Name) > maxRegexCaseNameRunes {
			return tools.InvalidField("testCases["+itoa(i)+"].name",
				[]int{0, maxRegexCaseNameRunes}, utf8.RuneCountInString(testCase.Name))
		}
	}
	return r.Input.Validate("input")
}

// isKnownFlag 报告标志是否受支持。
func isKnownFlag(flag string) bool {
	switch flag {
	case RegexFlagIgnoreCase, RegexFlagMultiline, RegexFlagDotAll, RegexFlagExtended:
		return true
	default:
		return false
	}
}

// itoa 把非负整数转成字符串。
func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	digits := make([]byte, 0, 8)
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	return string(digits)
}

// applyExtendedMode 把表达式转成扩展模式（PCRE 的 x 标志）。
//
// 扩展模式的语义：忽略**字符类外**的空白，`#` 到行尾是注释。
//
// 被忽略的字符直接**删除**：扩展模式下「a b」与「ab」等价，
// 把空白换成空格并不能达到这个效果（空白仍然参与匹配）。
// 字符类内的空白与 `#` 是字面量，必须保留。
func applyExtendedMode(pattern string) string {
	var out strings.Builder
	out.Grow(len(pattern))

	inClass := false
	escaped := false
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		if escaped {
			out.WriteByte(c)
			escaped = false
			continue
		}
		switch c {
		case '\\':
			out.WriteByte(c)
			escaped = true
		case '[':
			inClass = true
			out.WriteByte(c)
		case ']':
			inClass = false
			out.WriteByte(c)
		case '#':
			if inClass {
				out.WriteByte(c)
				continue
			}
			// 注释到行尾：整段删除。
			for i < len(pattern) && pattern[i] != '\n' {
				i++
			}
		default:
			if inClass {
				out.WriteByte(c)
				continue
			}
			switch c {
			case ' ', '\t', '\n', '\r', '\v', '\f':
				// 扩展模式：字符类外的空白无意义，直接忽略。
			default:
				out.WriteByte(c)
			}
		}
	}
	return out.String()
}
