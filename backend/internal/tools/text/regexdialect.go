package text

import (
	"strings"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// RegexDialect 是本仓库使用的正则方言标识。
//
// 三个正则工具的响应都带 `dialect`，取值固定为本常量：
// 服务端使用 Go 标准库 `regexp`，即 RE2 语法（线性时间，无回溯）。
const RegexDialect = "RE2"

// RegexNote 是一条用**稳定码 + 参数**表达的说明。
//
// 后端**不**返回面向用户的散文：`code` 由前端 i18n 组装文案，
// `params` 只放枚举型取值（构造名、字符类、语言名等）。
type RegexNote struct {
	// Code 是稳定码。
	Code string `json:"code"`
	// Params 是插值参数；无参数时省略。
	Params map[string]any `json:"params,omitempty"`
}

// RegexDialectNote 是一条方言差异说明。
//
// 与 [RegexNote] 同构：单独命名是为了让文档与测试指向同一概念。
type RegexDialectNote = RegexNote

// 方言差异码（稳定码）。
//
// 前半部分是 **RE2 不支持**、但其他方言常见的构造：出现即意味着编译必然失败，
// 因此此时返回**可读结论**（而非 400），把「为什么」讲清楚。
// 后半部分是 RE2 **接受**、但与其他方言语义不同的构造：照常匹配，附提示。
const (
	// RegexNoteLookahead 前向断言 `(?=…)` / `(?!…)`。
	RegexNoteLookahead = "lookahead"
	// RegexNoteLookbehind 后向断言 `(?<=…)` / `(?<!…)`。
	RegexNoteLookbehind = "lookbehind"
	// RegexNoteBackreference 反向引用 `\1` / `\k<name>`。
	RegexNoteBackreference = "backreference"
	// RegexNoteAtomicGroup 原子分组 `(?>…)`。
	RegexNoteAtomicGroup = "atomicGroup"
	// RegexNotePossessiveQuantifier 占有量词 `a*+`。
	RegexNotePossessiveQuantifier = "possessiveQuantifier"
	// RegexNoteRecursion 递归/子模式调用 `(?R)` / `(?&name)`。
	RegexNoteRecursion = "recursion"
	// RegexNoteConditional 条件式 `(?(1)…)`。
	RegexNoteConditional = "conditional"
	// RegexNoteInlineComment 内联注释 `(?#…)`。
	RegexNoteInlineComment = "inlineComment"
	// RegexNoteEndAnchor 结束锚点 `\Z`。
	RegexNoteEndAnchor = "endAnchor"
	// RegexNoteUnsupportedEscape 其他 RE2 不接受的转义（`\G` / `\K` / `\C`）。
	RegexNoteUnsupportedEscape = "unsupportedEscape"
	// RegexNoteExtendedFlag 内联扩展标志 `(?x)`（RE2 不接受，本工具用具名标志 `x`）。
	RegexNoteExtendedFlag = "extendedFlag"

	// RegexNoteAsciiClass 字符类仅按 ASCII 解释（`\d` / `\w` / `\s` / `\b`）。
	RegexNoteAsciiClass = "asciiClass"
	// RegexNotePosixClass POSIX 字符类 `[[:alpha:]]`。
	RegexNotePosixClass = "posixClass"
	// RegexNoteNamedGroup 命名分组语法差异。
	RegexNoteNamedGroup = "namedGroup"
	// RegexNoteInlineFlags 内联标志 `(?i)` / `(?i:…)`。
	RegexNoteInlineFlags = "inlineFlags"
	// RegexNoteUngreedy 非贪婪整体标志 `(?U)`。
	RegexNoteUngreedy = "ungreedy"
	// RegexNoteAbsoluteAnchor 绝对锚点 `\A` / `\z`。
	RegexNoteAbsoluteAnchor = "absoluteAnchor"
	// RegexNoteUnicodeProperty Unicode 属性类 `\p{…}`。
	RegexNoteUnicodeProperty = "unicodeProperty"
	// RegexNoteQuoteEscape 引用转义 `\Q…\E`。
	RegexNoteQuoteEscape = "quoteEscape"
	// RegexNoteDollarEnd `$` 的结尾语义（Python 会匹配末尾换行之前）。
	RegexNoteDollarEnd = "dollarEnd"
)

// regexNoteOrder 是方言差异码的**稳定输出顺序**。
//
// 输出按此顺序排列，而不是按出现位置：同样的表达式在任何调用下
// 都得到逐字一致的结果，便于契约测试与前端渲染。
var regexNoteOrder = []string{
	RegexNoteLookahead,
	RegexNoteLookbehind,
	RegexNoteBackreference,
	RegexNoteAtomicGroup,
	RegexNotePossessiveQuantifier,
	RegexNoteRecursion,
	RegexNoteConditional,
	RegexNoteInlineComment,
	RegexNoteEndAnchor,
	RegexNoteUnsupportedEscape,
	RegexNoteExtendedFlag,
	RegexNoteAsciiClass,
	RegexNotePosixClass,
	RegexNoteNamedGroup,
	RegexNoteInlineFlags,
	RegexNoteUngreedy,
	RegexNoteAbsoluteAnchor,
	RegexNoteUnicodeProperty,
	RegexNoteQuoteEscape,
	RegexNoteDollarEnd,
}

// regexUnsupportedNotes 是「RE2 不接受」的方言差异码集合。
var regexUnsupportedNotes = map[string]bool{
	RegexNoteLookahead:            true,
	RegexNoteLookbehind:           true,
	RegexNoteBackreference:        true,
	RegexNoteAtomicGroup:          true,
	RegexNotePossessiveQuantifier: true,
	RegexNoteRecursion:            true,
	RegexNoteConditional:          true,
	RegexNoteInlineComment:        true,
	RegexNoteEndAnchor:            true,
	RegexNoteUnsupportedEscape:    true,
	RegexNoteExtendedFlag:         true,
}

// regexDialectNotes 按**固定构造清单**扫描表达式，返回方言差异说明。
//
// 只做字形扫描，不做通用推断：清单外的构造一律不提示。
// 这也是刻意为之——「猜」出来的差异比不提示更糟。
func regexDialectNotes(pattern string, flags []string) []RegexDialectNote {
	if pattern == "" {
		return []RegexDialectNote{}
	}

	// code → 参数集（按出现顺序去重）。
	collected := map[string][]map[string]any{}
	seen := map[string]bool{}

	add := func(code string, params map[string]any) {
		// 按**码**去重：一条说明足以表达「这类构造存在」，
		// 重复出现（`\d\d\d`）不该让列表变长。
		if seen[code] {
			return
		}
		seen[code] = true
		collected[code] = append(collected[code], params)
	}

	inClass := false
	extended := containsString(flags, RegexFlagExtended)

	for i := 0; i < len(pattern); i++ {
		c := pattern[i]

		// 转义序列：跨字符类内外都按同一张表识别。
		if c == '\\' {
			i++
			if i >= len(pattern) {
				break
			}
			e := pattern[i]
			switch e {
			case 'd', 'D', 'w', 'W', 's', 'S', 'b', 'B':
				add(RegexNoteAsciiClass, map[string]any{"class": "\\" + string(e)})
			case 'p', 'P':
				property := "\\" + string(e)
				if i+1 < len(pattern) && pattern[i+1] == '{' {
					if end := strings.IndexByte(pattern[i+1:], '}'); end >= 0 {
						property = pattern[i : i+1+end+1]
						i += 1 + end
					}
				}
				add(RegexNoteUnicodeProperty, map[string]any{"property": property})
			case 'A', 'z':
				add(RegexNoteAbsoluteAnchor, map[string]any{"anchor": "\\" + string(e)})
			case 'Z':
				add(RegexNoteEndAnchor, map[string]any{"construct": "\\Z"})
			case 'Q':
				// \Q…\E 之间的内容按字面量处理：跳过，避免误判里面的元字符。
				add(RegexNoteQuoteEscape, map[string]any{"construct": "\\Q...\\E"})
				if end := strings.Index(pattern[i+1:], `\E`); end >= 0 {
					i += end + 2
				}
			case 'G', 'K', 'C':
				add(RegexNoteUnsupportedEscape, map[string]any{"construct": "\\" + string(e)})
			case '1', '2', '3', '4', '5', '6', '7', '8', '9':
				add(RegexNoteBackreference, map[string]any{"construct": "\\" + string(e)})
			case 'k':
				if i+1 < len(pattern) && pattern[i+1] == '<' {
					add(RegexNoteBackreference, map[string]any{"construct": "\\k<...>"})
				}
			}
			continue
		}

		if inClass {
			// POSIX 字符类 [[:alpha:]]：`[` 后紧跟 `:`。
			if c == '[' && i+1 < len(pattern) && pattern[i+1] == ':' {
				if end := strings.Index(pattern[i:], ":]"); end >= 0 {
					name := pattern[i : i+end+2]
					add(RegexNotePosixClass, map[string]any{"name": name})
					i += end + 1
					continue
				}
			}
			if c == ']' {
				inClass = false
			}
			continue
		}

		switch c {
		case '[':
			inClass = true
		case '(':
			note := groupNote(pattern[i:], extended)
			if note != nil {
				add(note.Code, note.Params)
			}
		case '*', '+', '?', '}':
			// 占有量词：量词后紧跟 `+`（`}` 覆盖 `{m,n}+`）。
			if i+1 < len(pattern) && pattern[i+1] == '+' {
				add(RegexNotePossessiveQuantifier, map[string]any{"construct": string(c) + "+"})
				i++
			}
		case '$':
			// `$` 在 Python 等方言里也会匹配「末尾换行之前」；
			// 多行模式下两边语义一致，因此只在未开启 `m` 时提示。
			if !containsString(flags, RegexFlagMultiline) {
				add(RegexNoteDollarEnd, nil)
			}
		}
	}

	out := make([]RegexDialectNote, 0, len(collected))
	for _, code := range regexNoteOrder {
		for _, params := range collected[code] {
			out = append(out, RegexDialectNote{Code: code, Params: params})
		}
	}
	return out
}

// groupNote 识别 `(` 开头的组构造。
//
// prefix 从 `(` 开始；不是特殊构造时返回 nil。
func groupNote(prefix string, extended bool) *RegexDialectNote {
	if len(prefix) < 2 || prefix[1] != '?' {
		return nil
	}
	rest := prefix[2:]

	switch {
	case strings.HasPrefix(rest, "="):
		return &RegexDialectNote{Code: RegexNoteLookahead, Params: map[string]any{"construct": "(?="}}
	case strings.HasPrefix(rest, "!"):
		return &RegexDialectNote{Code: RegexNoteLookahead, Params: map[string]any{"construct": "(?!"}}
	case strings.HasPrefix(rest, "<="):
		return &RegexDialectNote{Code: RegexNoteLookbehind, Params: map[string]any{"construct": "(?<="}}
	case strings.HasPrefix(rest, "<!"):
		return &RegexDialectNote{Code: RegexNoteLookbehind, Params: map[string]any{"construct": "(?<!"}}
	case strings.HasPrefix(rest, ">"):
		return &RegexDialectNote{Code: RegexNoteAtomicGroup, Params: map[string]any{"construct": "(?>"}}
	case strings.HasPrefix(rest, "P<"):
		return &RegexDialectNote{Code: RegexNoteNamedGroup, Params: map[string]any{"syntax": "python"}}
	case strings.HasPrefix(rest, "<"):
		return &RegexDialectNote{Code: RegexNoteNamedGroup, Params: map[string]any{"syntax": "angle"}}
	case strings.HasPrefix(rest, "("):
		return &RegexDialectNote{Code: RegexNoteConditional, Params: map[string]any{"construct": "(?(...)"}}
	case strings.HasPrefix(rest, "R"), strings.HasPrefix(rest, "&"):
		return &RegexDialectNote{Code: RegexNoteRecursion, Params: map[string]any{"construct": "(?" + rest[:1] + "...)"}}
	case strings.HasPrefix(rest, "0") && len(rest) > 1 && rest[1] == ')':
		return &RegexDialectNote{Code: RegexNoteRecursion, Params: map[string]any{"construct": "(?0)"}}
	case strings.HasPrefix(rest, "#"):
		return &RegexDialectNote{Code: RegexNoteInlineComment, Params: map[string]any{"construct": "(?#...)"}}
	case strings.HasPrefix(rest, "U"):
		return &RegexDialectNote{Code: RegexNoteUngreedy, Params: map[string]any{"construct": "(?U)"}}
	case strings.HasPrefix(rest, "x"):
		// 本工具的 `x` 是可勾选标志（编译前预处理）；写成内联 (?x) 会被 RE2 拒绝。
		return &RegexDialectNote{Code: RegexNoteExtendedFlag, Params: map[string]any{"construct": "(?x)"}}
	}

	// 内联标志 (?ims) / (?ims:…) / (?-ims:…)。
	if run := inlineFlagRun(rest); run != "" {
		if extended && strings.Contains(run, "x") {
			return nil
		}
		return &RegexDialectNote{Code: RegexNoteInlineFlags, Params: map[string]any{"flags": run}}
	}
	return nil
}

// inlineFlagRun 取出 `(?…` 里 `)` 或 `:` 之前的内联标志串。
//
// 只接受 RE2 认识的内联标志字符；含其他字符时返回空串，避免误判。
func inlineFlagRun(rest string) string {
	end := strings.IndexAny(rest, ":)")
	if end <= 0 {
		return ""
	}
	run := rest[:end]
	for _, r := range run {
		if !strings.ContainsRune("imsuU-", r) {
			return ""
		}
	}
	return run
}

// hasUnsupportedDialectNote 报告说明里是否含「RE2 不接受」的构造。
func hasUnsupportedDialectNote(notes []RegexDialectNote) bool {
	for _, note := range notes {
		if regexUnsupportedNotes[note.Code] {
			return true
		}
	}
	return false
}

// regexDialectWarnings 把方言差异说明转成警告码。
//
// 警告**不改变**结果可用性：即使匹配失败，说明本身依然值得展示。
func regexDialectWarnings(notes []RegexDialectNote) []toolerr.Warning {
	if len(notes) == 0 {
		return nil
	}
	return []toolerr.Warning{toolerr.NewWarning(toolerr.WarnRegexDialectDifference, map[string]any{
		"dialect": RegexDialect,
		"count":   len(notes),
	})}
}

// 目标语言标识（`literals[].language` 的取值）。
const (
	// RegexLanguageGo 是 Go（RE2）。
	RegexLanguageGo = "go"
	// RegexLanguageJavaScript 是 JavaScript。
	RegexLanguageJavaScript = "javascript"
	// RegexLanguagePython 是 Python。
	RegexLanguagePython = "python"
	// RegexLanguageJava 是 Java。
	RegexLanguageJava = "java"
	// RegexLanguageDotNet 是 .NET。
	RegexLanguageDotNet = "dotnet"
)

// regexLiteralLanguages 是目标语言的**稳定输出顺序**。
var regexLiteralLanguages = []string{
	RegexLanguageGo,
	RegexLanguageJavaScript,
	RegexLanguagePython,
	RegexLanguageJava,
	RegexLanguageDotNet,
}

// 字面量说明码（稳定码）。
const (
	// RegexLiteralGoRaw 使用 Go 反引号原始字符串。
	RegexLiteralGoRaw = "goRawString"
	// RegexLiteralGoQuoted 使用 Go 双引号转义字符串。
	RegexLiteralGoQuoted = "goQuotedString"
	// RegexLiteralInlineFlags 标志以 `(?ims)` 内联写在表达式里。
	RegexLiteralInlineFlags = "flagsInline"
	// RegexLiteralSeparateFlags 标志作为该语言的独立参数传入。
	RegexLiteralSeparateFlags = "flagsSeparate"
	// RegexLiteralPlain 无标志，直接使用。
	RegexLiteralPlain = "plainString"
)

// RegexLiteral 是一个目标语言的字符串字面量。
type RegexLiteral struct {
	// Language 是目标语言：go / javascript / python / java / dotnet。
	Language string `json:"language"`
	// Literal 是可以直接粘贴进源码的字面量（不含语言前缀/分号）。
	Literal string `json:"literal"`
	// Note 是字面量的用法说明（稳定码 + 参数）。
	Note *RegexNote `json:"note,omitempty"`
}

// regexLiterals 生成各目标语言的字符串字面量。
//
// 转义全部在**后端**完成：前端不做任何正则或字符串转义运算。
// 返回固定 5 项，顺序稳定。
func regexLiterals(pattern string, flags []string) []RegexLiteral {
	effective := pattern
	if containsString(flags, RegexFlagExtended) {
		effective = applyExtendedMode(effective)
	}

	// 内联标志只对 Go 有效：其他语言的标志通过独立参数传入。
	inline := ""
	separateFlags := make([]string, 0, 3)
	for _, flag := range []string{RegexFlagIgnoreCase, RegexFlagMultiline, RegexFlagDotAll} {
		if containsString(flags, flag) {
			inline += flag
			separateFlags = append(separateFlags, flag)
		}
	}
	goSource := effective
	if inline != "" {
		goSource = "(?" + inline + ")" + goSource
	}

	out := make([]RegexLiteral, 0, len(regexLiteralLanguages))
	for _, language := range regexLiteralLanguages {
		switch language {
		case RegexLanguageGo:
			out = append(out, goLiteral(goSource, inline))
		default:
			out = append(out, RegexLiteral{
				Language: language,
				Literal:  quotedLiteral(effective),
				Note:     separateFlagsNote(separateFlags),
			})
		}
	}
	return out
}

// goLiteral 生成 Go 字面量：优先反引号原始字符串。
func goLiteral(source, inline string) RegexLiteral {
	note := &RegexNote{Code: RegexLiteralGoRaw}
	if inline != "" {
		note = &RegexNote{
			Code:   RegexLiteralInlineFlags,
			Params: map[string]any{"flags": strings.Split(inline, "")},
		}
	}

	// 原始字符串不能包含反引号，也不能包含回车（Go 会丢弃 CR）。
	if !strings.ContainsAny(source, "`\r") {
		body := source
		raw := "`" + body + "`"
		return RegexLiteral{Language: RegexLanguageGo, Literal: raw, Note: note}
	}

	reason := "backtick"
	if !strings.Contains(source, "`") {
		reason = "control"
	}
	return RegexLiteral{
		Language: RegexLanguageGo,
		Literal:  quotedLiteral(source),
		Note: &RegexNote{
			Code:   RegexLiteralGoQuoted,
			Params: map[string]any{"reason": reason},
		},
	}
}

// separateFlagsNote 生成「标志作为独立参数传入」的说明。
func separateFlagsNote(flags []string) *RegexNote {
	if len(flags) == 0 {
		return &RegexNote{Code: RegexLiteralPlain}
	}
	return &RegexNote{Code: RegexLiteralSeparateFlags, Params: map[string]any{"flags": flags}}
}

// quotedLiteral 生成双引号转义字符串字面量。
//
// 只转义**宿主语言字符串**关心的字符：反斜杠、双引号、换行、回车、制表。
// 正则元字符（`.` `*` `\d` …）保持原样：它们属于正则语法，不属于字符串语法。
func quotedLiteral(source string) string {
	var out strings.Builder
	out.Grow(len(source) + 2)
	out.WriteByte('"')
	for i := 0; i < len(source); i++ {
		switch c := source[i]; c {
		case '\\':
			out.WriteString(`\\`)
		case '"':
			out.WriteString(`\"`)
		case '\n':
			out.WriteString(`\n`)
		case '\r':
			out.WriteString(`\r`)
		case '\t':
			out.WriteString(`\t`)
		default:
			out.WriteByte(c)
		}
	}
	out.WriteByte('"')
	return out.String()
}
