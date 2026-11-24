package text

import (
	"strings"
	"testing"
)

// TestRegexDialectNotes 断言固定构造清单能被识别。
func TestRegexDialectNotes(t *testing.T) {
	cases := []struct {
		name    string
		pattern string
		flags   []string
		want    []string
	}{
		{"前向断言", `a(?=b)`, nil, []string{RegexNoteLookahead}},
		{"否定前向断言", `a(?!b)`, nil, []string{RegexNoteLookahead}},
		{"后向断言", `(?<=a)b`, nil, []string{RegexNoteLookbehind}},
		{"反向引用", `(a)\1`, nil, []string{RegexNoteBackreference}},
		{"命名引用", `(?<n>a)\k<n>`, nil, []string{RegexNoteBackreference, RegexNoteNamedGroup}},
		{"ASCII 字符类", `\d\w\s`, nil, []string{RegexNoteAsciiClass}},
		{"单词边界", `\bfoo\b`, nil, []string{RegexNoteAsciiClass}},
		{"POSIX 类", `[[:alpha:]]`, nil, []string{RegexNotePosixClass}},
		{"命名分组", `(?P<n>a)`, nil, []string{RegexNoteNamedGroup}},
		{"原子分组", `(?>a)`, nil, []string{RegexNoteAtomicGroup}},
		{"占有量词", `a*+`, nil, []string{RegexNotePossessiveQuantifier}},
		{"条件式", `(?(1)a)`, nil, []string{RegexNoteConditional}},
		{"内联注释", `(?#note)a`, nil, []string{RegexNoteInlineComment}},
		{"扩展内联标志", `(?x)a`, nil, []string{RegexNoteExtendedFlag}},
		{"内联忽略大小写", `(?i)abc`, nil, []string{RegexNoteInlineFlags}},
		{"非贪婪整体", `(?U)a+`, nil, []string{RegexNoteUngreedy}},
		{"绝对锚点", `\Aabc\z`, nil, []string{RegexNoteAbsoluteAnchor}},
		{"结束锚点 Z", `abc\Z`, nil, []string{RegexNoteEndAnchor}},
		{"Unicode 属性", `\p{Han}`, nil, []string{RegexNoteUnicodeProperty}},
		{"引用转义", `\Qa.b\E`, nil, []string{RegexNoteQuoteEscape}},
		{"不支持转义", `\Gfoo`, nil, []string{RegexNoteUnsupportedEscape}},
		{"美元结尾", `abc$`, nil, []string{RegexNoteDollarEnd}},
		{"多行下美元不提示", `abc$`, []string{RegexFlagMultiline}, nil},
		{"转义后的字面量不误判", `\(\?=`, nil, nil},
		{"字符类内的美元不提示", `[$]`, nil, nil},
		{"普通表达式", `^abc$`, nil, []string{RegexNoteDollarEnd}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			notes := regexDialectNotes(tc.pattern, tc.flags)
			got := noteCodes(notes)
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Errorf("regexDialectNotes(%q) 码 = %v，期望 %v", tc.pattern, got, tc.want)
			}
		})
	}
}

// TestRegexDialectNotesDedupAndOrder 断言同码去重且顺序稳定。
func TestRegexDialectNotesDedupAndOrder(t *testing.T) {
	notes := regexDialectNotes(`\d\d(?i)a\d`, nil)
	codes := noteCodes(notes)
	want := []string{RegexNoteAsciiClass, RegexNoteInlineFlags}
	if strings.Join(codes, ",") != strings.Join(want, ",") {
		t.Errorf("码 = %v，期望 %v（并集去重、按固定顺序）", codes, want)
	}
	if len(notes[0].Params) == 0 {
		t.Error("asciiClass 应带 class 参数")
	}
}

// TestRegexDialectNotesEmpty 断言空表达式返回空数组而不是 nil。
func TestRegexDialectNotesEmpty(t *testing.T) {
	notes := regexDialectNotes("", nil)
	if notes == nil {
		t.Fatal("应返回空数组，保证 JSON 序列化为 []")
	}
	if len(notes) != 0 {
		t.Errorf("空表达式不应有说明，实际 %+v", notes)
	}
}

// TestHasUnsupportedDialectNote 断言「RE2 不接受」与「语义差异」被正确区分。
func TestHasUnsupportedDialectNote(t *testing.T) {
	if !hasUnsupportedDialectNote(regexDialectNotes(`a(?=b)`, nil)) {
		t.Error("前向断言应被判定为不支持")
	}
	if hasUnsupportedDialectNote(regexDialectNotes(`\d+`, nil)) {
		t.Error("\\d 只是语义差异，不应判定为不支持")
	}
}

// TestRegexDialectWarnings 断言警告只在有说明时产生。
func TestRegexDialectWarnings(t *testing.T) {
	if warnings := regexDialectWarnings(nil); warnings != nil {
		t.Errorf("无说明不应有警告，实际 %+v", warnings)
	}
	warnings := regexDialectWarnings(regexDialectNotes(`(?i)a`, nil))
	if len(warnings) != 1 {
		t.Fatalf("警告数 = %d，期望 1", len(warnings))
	}
	if warnings[0].Code != "REGEX_DIALECT_DIFFERENCE" {
		t.Errorf("警告码 = %s", warnings[0].Code)
	}
	if warnings[0].Params["dialect"] != RegexDialect {
		t.Errorf("警告参数 dialect = %v", warnings[0].Params["dialect"])
	}
	if warnings[0].Params["count"] != 1 {
		t.Errorf("警告参数 count = %v，期望 1", warnings[0].Params["count"])
	}
}

// TestRegexLiteralsLanguages 断言五个语言的输出顺序稳定。
func TestRegexLiteralsLanguages(t *testing.T) {
	literals := regexLiterals(`^a\.c$`, nil)
	if len(literals) != 5 {
		t.Fatalf("字面量条数 = %d，期望 5", len(literals))
	}
	want := []string{"go", "javascript", "python", "java", "dotnet"}
	for i, literal := range literals {
		if literal.Language != want[i] {
			t.Errorf("第 %d 项语言 = %q，期望 %q", i, literal.Language, want[i])
		}
	}
}

// TestRegexLiteralsGoRaw 断言 Go 优先使用反引号原始字符串。
func TestRegexLiteralsGoRaw(t *testing.T) {
	literals := regexLiterals(`^a\.c$`, nil)
	goLiteral := literals[0]
	if goLiteral.Literal != "`^a\\.c$`" {
		t.Errorf("Go 字面量 = %s，期望反引号原始字符串", goLiteral.Literal)
	}
	if goLiteral.Note == nil || goLiteral.Note.Code != RegexLiteralGoRaw {
		t.Errorf("Go 说明 = %+v，期望 %s", goLiteral.Note, RegexLiteralGoRaw)
	}
}

// TestRegexLiteralsGoQuotedFallback 断言含反引号时回退到双引号。
func TestRegexLiteralsGoQuotedFallback(t *testing.T) {
	literals := regexLiterals("`a`", nil)
	goLiteral := literals[0]
	if !strings.HasPrefix(goLiteral.Literal, "\"") {
		t.Errorf("Go 字面量 = %s，期望双引号形式", goLiteral.Literal)
	}
	if goLiteral.Note == nil || goLiteral.Note.Code != RegexLiteralGoQuoted {
		t.Fatalf("Go 说明 = %+v，期望 %s", goLiteral.Note, RegexLiteralGoQuoted)
	}
	if goLiteral.Note.Params["reason"] != "backtick" {
		t.Errorf("回退原因 = %v，期望 backtick", goLiteral.Note.Params["reason"])
	}
}

// TestRegexLiteralsInlineFlags 断言 Go 把标志内联，其它语言作为独立参数。
func TestRegexLiteralsInlineFlags(t *testing.T) {
	literals := regexLiterals(`abc`, []string{RegexFlagIgnoreCase, RegexFlagMultiline})
	if literals[0].Literal != "`(?im)abc`" {
		t.Errorf("Go 字面量 = %s，期望内联 (?im)", literals[0].Literal)
	}
	if literals[0].Note == nil || literals[0].Note.Code != RegexLiteralInlineFlags {
		t.Errorf("Go 说明 = %+v", literals[0].Note)
	}
	pythonLiteral := literals[2]
	if pythonLiteral.Literal != `"abc"` {
		t.Errorf("Python 字面量 = %s，期望纯字符串", pythonLiteral.Literal)
	}
	if pythonLiteral.Note == nil || pythonLiteral.Note.Code != RegexLiteralSeparateFlags {
		t.Fatalf("Python 说明 = %+v", pythonLiteral.Note)
	}
	flags, ok := pythonLiteral.Note.Params["flags"].([]string)
	if !ok || len(flags) != 2 {
		t.Errorf("Python 标志参数 = %v", pythonLiteral.Note.Params["flags"])
	}
}

// TestRegexLiteralsExtendedMode 断言扩展模式在字面量里已预处理。
func TestRegexLiteralsExtendedMode(t *testing.T) {
	literals := regexLiterals("a b", []string{RegexFlagExtended})
	if literals[0].Literal != "`ab`" {
		t.Errorf("Go 字面量 = %s，期望扩展模式已删除空白", literals[0].Literal)
	}
}

// TestRegexLiteralsEscaping 断言宿主语言转义只处理字符串语法。
func TestRegexLiteralsEscaping(t *testing.T) {
	literals := regexLiterals("a\"b\\\\c\nd", nil)
	for _, literal := range literals {
		if literal.Language == "go" {
			continue
		}
		if !strings.HasPrefix(literal.Literal, "\"") || !strings.HasSuffix(literal.Literal, "\"") {
			t.Errorf("%s 字面量 = %s，应为双引号字符串", literal.Language, literal.Literal)
		}
		if strings.Contains(literal.Literal, "\n") {
			t.Errorf("%s 字面量含裸换行：%s", literal.Language, literal.Literal)
		}
		if !strings.Contains(literal.Literal, "\\\"") {
			t.Errorf("%s 字面量未转义双引号：%s", literal.Language, literal.Literal)
		}
		if !strings.Contains(literal.Literal, "\\n") {
			t.Errorf("%s 字面量未转义换行：%s", literal.Language, literal.Literal)
		}
	}
}

// noteCodes 取出说明的码序列。
func noteCodes(notes []RegexDialectNote) []string {
	out := make([]string, 0, len(notes))
	for _, note := range notes {
		out = append(out, note.Code)
	}
	return out
}
