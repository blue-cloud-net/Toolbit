package text

import (
	"errors"
	"regexp"
	"regexp/syntax"
	"strings"
	"unicode/utf8"
)

// maxRegexPatternBytes 是正则表达式的字节上限。
//
// 三个正则工具共用同一上限：64 KiB 足以容纳人工维护的表达式，
// 又能挡住拿表达式当数据的滥用。
const maxRegexPatternBytes = 64 * 1024

// RegexPosition 是表达式中的行列位置。
//
// 列按**字符**（Unicode 码点）计数，与 JSON 错误的行列语义一致；
// 需要字节位置时读 `offset`。
type RegexPosition struct {
	// Line 是行号，从 1 开始。
	Line int `json:"line"`
	// Column 是列号，从 1 开始（按字符计）。
	Column int `json:"column"`
}

// RegexError 是正则表达式的语法错误。
//
// 只回**稳定码与数值位置**，不回 Go 的英文原文、也不回用户输入：
// 文案由前端 i18n 按 `messageCode` 组装。
type RegexError struct {
	// MessageCode 是稳定的错误码（见 regexSyntaxCodes）。
	MessageCode string `json:"messageCode"`
	// Offset 是错误在用户表达式中的字节偏移；无法定位时为 -1。
	Offset int `json:"offset"`
	// Position 是错误所在行列；无法定位时为 null。
	Position *RegexPosition `json:"position"`
}

// regexSyntaxCodes 把 Go 的 syntax.ErrorCode 映射成稳定码。
//
// Go 的取值是英文句子，直接当码用既不稳定也不便本地化；
// 这里做一次性映射，未知取值回退到 `syntaxError`。
var regexSyntaxCodes = map[syntax.ErrorCode]string{
	syntax.ErrInternalError:         "internalError",
	syntax.ErrInvalidCharClass:      "invalidCharClass",
	syntax.ErrInvalidCharRange:      "invalidCharRange",
	syntax.ErrInvalidEscape:         "invalidEscape",
	syntax.ErrInvalidNamedCapture:   "invalidNamedCapture",
	syntax.ErrInvalidPerlOp:         "invalidPerlOp",
	syntax.ErrInvalidRepeatOp:       "invalidRepeatOp",
	syntax.ErrInvalidRepeatSize:     "invalidRepeatSize",
	syntax.ErrInvalidUTF8:           "invalidUTF8",
	syntax.ErrLarge:                 "expressionTooLarge",
	syntax.ErrMissingBracket:        "missingBracket",
	syntax.ErrMissingParen:          "missingParen",
	syntax.ErrMissingRepeatArgument: "missingRepeatArgument",
	syntax.ErrNestingDepth:          "nestingDepthExceeded",
	syntax.ErrTrailingBackslash:     "trailingBackslash",
	syntax.ErrUnexpectedParen:       "unexpectedParen",
}

// regexSyntaxFallbackCode 是无法映射时的兜底码。
const regexSyntaxFallbackCode = "syntaxError"

// emptyPatternError 是「生成结果为空」的错误描述。
func emptyPatternError() *RegexError {
	return &RegexError{MessageCode: "emptyPattern", Offset: -1}
}

// buildRegexError 从编译错误中提取稳定码与位置。
//
// `pattern` 是**用户看到的表达式**（不含内部标志前缀）：位置按它计算，
// 前端才能把光标定位到用户真正写错的地方。
func buildRegexError(pattern string, err error) *RegexError {
	out := &RegexError{MessageCode: regexSyntaxFallbackCode, Offset: -1}

	var syntaxErr *syntax.Error
	if errors.As(err, &syntaxErr) {
		if code, ok := regexSyntaxCodes[syntaxErr.Code]; ok {
			out.MessageCode = code
		}
		switch {
		case syntaxErr.Code == syntax.ErrTrailingBackslash && len(pattern) > 0:
			// 尾随反斜杠的 Expr 是空串：错误一定在最后一个字节上。
			out.Offset = len(pattern) - 1
		case syntaxErr.Expr != "":
			// Go 不提供偏移：Expr 是出错处的**原文片段**，按它回查位置。
			if idx := strings.Index(pattern, syntaxErr.Expr); idx >= 0 {
				out.Offset = idx
			}
		}
	}

	if out.Offset >= 0 {
		line, column := lineColumn(pattern, out.Offset)
		out.Position = &RegexPosition{Line: line, Column: column}
	}
	return out
}

// lineColumn 计算字节偏移对应的行列（列按字符计）。
func lineColumn(source string, offset int) (int, int) {
	if offset < 0 || offset > len(source) {
		return 1, 1
	}
	before := source[:offset]
	line := strings.Count(before, "\n") + 1
	segment := before
	if lastNewline := strings.LastIndex(before, "\n"); lastNewline >= 0 {
		segment = before[lastNewline+1:]
	}
	return line, utf8.RuneCountInString(segment) + 1
}

// regexSource 把表达式与标志拼成 Go 正则使用的源码。
//
// 扩展模式（x）**不是** Go 的标志：Go 的 regexp 不支持 `(?x)`，
// 直接拼上去会让**任何**勾选扩展模式的表达式都编译失败。
// 因此先在编译前做等价预处理（删除字符类外的空白与 `#` 注释）。
//
// 返回的 prefixLen 是内部标志前缀的长度（无前缀时为 0），
// 供调用方把偏移换算回用户表达式的坐标。
func regexSource(pattern string, flags []string) (source string, prefixLen int) {
	prefix := ""
	for _, flag := range []string{RegexFlagIgnoreCase, RegexFlagMultiline, RegexFlagDotAll} {
		if containsString(flags, flag) {
			prefix += flag
		}
	}

	source = pattern
	if containsString(flags, RegexFlagExtended) {
		source = applyExtendedMode(source)
	}
	if prefix != "" {
		source = "(?" + prefix + ")" + source
		prefixLen = len(prefix) + 3
	}
	return source, prefixLen
}

// compileRegex 编译表达式，并返回可回显的语法错误。
//
// 编译成功时返回表达式与 nil；失败时返回 nil 与错误描述。
// 调用方决定失败是 400（`INVALID_REGEX`）还是可读结论：
// 方言已知构造返回后者，见 `RegexTester`。
func compileRegex(pattern string, flags []string) (*regexp.Regexp, *RegexError) {
	source, _ := regexSource(pattern, flags)
	expr, err := regexp.Compile(source)
	if err != nil {
		return nil, buildRegexError(pattern, err)
	}
	return expr, nil
}
