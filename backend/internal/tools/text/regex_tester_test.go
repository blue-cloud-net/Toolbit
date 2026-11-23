package text

import (
	"strings"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestRegexTesterMatch 断言基本匹配行为。
func TestRegexTesterMatch(t *testing.T) {
	result, err := RegexTester(&RegexTesterRequest{
		Pattern: `(\w+)@(\w+)\.com`,
		Input:   TextInput{Data: "mail: alice@example.com and bob@test.com"},
	})
	if err != nil {
		t.Fatalf("匹配失败：%v", err)
	}
	if result.Count != 2 {
		t.Fatalf("匹配数 = %d，期望 2", result.Count)
	}
	if result.Matches[0].Text != "alice@example.com" {
		t.Errorf("首条匹配 = %q", result.Matches[0].Text)
	}
	if len(result.Matches[0].Groups) != 2 {
		t.Fatalf("捕获组数 = %d，期望 2", len(result.Matches[0].Groups))
	}
	if result.Matches[0].Groups[1] != "example" {
		t.Errorf("第二捕获组 = %q，期望 example", result.Matches[0].Groups[1])
	}
	if result.Matches[0].Line != 1 || result.Matches[0].Column != 7 {
		t.Errorf("行列 = %d:%d，期望 1:7", result.Matches[0].Line, result.Matches[0].Column)
	}
	if result.Dialect != RegexDialect {
		t.Errorf("方言 = %q，期望 %q", result.Dialect, RegexDialect)
	}
	if len(result.Literals) != 5 {
		t.Errorf("字面量条数 = %d，期望 5", len(result.Literals))
	}
}

// TestRegexTesterFlags 断言标志生效。
func TestRegexTesterFlags(t *testing.T) {
	result, err := RegexTester(&RegexTesterRequest{
		Pattern: `abc`,
		Flags:   []string{RegexFlagIgnoreCase},
		Input:   TextInput{Data: "ABC"},
	})
	if err != nil {
		t.Fatalf("匹配失败：%v", err)
	}
	if result.Count != 1 {
		t.Fatalf("匹配数 = %d，期望 1", result.Count)
	}
}

// TestRegexTesterInvalidPattern 断言纯语法错误返回 INVALID_REGEX。
func TestRegexTesterInvalidPattern(t *testing.T) {
	_, err := RegexTester(&RegexTesterRequest{
		Pattern: `a(b`,
		Input:   TextInput{Data: "abc"},
	})
	assertCode(t, err, toolerr.CodeInvalidRegex)
}

// TestRegexTesterInvalidPatternCarriesCode 断言 400 只带稳定码，不回显表达式。
func TestRegexTesterInvalidPatternCarriesCode(t *testing.T) {
	_, err := RegexTester(&RegexTesterRequest{
		Pattern: `a(b`,
		Input:   TextInput{Data: "abc"},
	})
	toolErr, ok := err.(*toolerr.Error)
	if !ok {
		t.Fatalf("期望 *toolerr.Error，实际 %T", err)
	}
	code, _ := toolErr.Params["messageCode"].(string)
	if code == "" {
		t.Fatalf("参数应含 messageCode，实际 %v", toolErr.Params)
	}
	if code != "missingParen" {
		t.Errorf("messageCode = %q，期望 missingParen", code)
	}
	if _, ok := toolErr.Params["reason"]; ok {
		t.Error("不应再回 reason 散文")
	}
}

// TestRegexTesterLookaheadReported 断言前后向断言降级为可读结论。
//
// RE2 不支持前向断言：这是**方言**差异而不是用户写错，
// 因此返回 200 + valid=false + 方言说明（前端据此展示原因与警告）。
func TestRegexTesterLookaheadReported(t *testing.T) {
	result, err := RegexTester(&RegexTesterRequest{
		Pattern: `a(?=b)`,
		Input:   TextInput{Data: "ab"},
	})
	if err != nil {
		t.Fatalf("方言构造不应返回错误：%v", err)
	}
	if result.Valid {
		t.Error("RE2 不支持前向断言，valid 应为 false")
	}
	if result.Error == nil || result.Error.MessageCode == "" {
		t.Fatalf("应给出稳定错误码，实际 %+v", result.Error)
	}
	if len(result.DialectNotes) == 0 {
		t.Fatal("应给出方言说明")
	}
	if !hasUnsupportedDialectNote(result.DialectNotes) {
		t.Errorf("说明应可判定为「RE2 不接受」，实际 %+v", result.DialectNotes)
	}
	if !hasNoteCode(result.DialectNotes, RegexNoteLookahead) {
		t.Errorf("应包含 lookahead 说明，实际 %+v", result.DialectNotes)
	}
	if len(result.Matches) != 0 || len(result.Cases) != 0 {
		t.Error("非法表达式不应给出匹配或用例结果")
	}
	if len(result.Literals) != 5 {
		t.Errorf("字面量条数 = %d，期望 5", len(result.Literals))
	}
}

// TestRegexTesterTestCases 断言正反例统计。
//
// 语义：`passed` 统计「实际结果符合期望」的用例。
// `^a.c$` 匹配 "abc" 且不匹配 "xyz"，因此两条都通过；
// 第三条故意把期望写反，用来证明 failed 会被计数。
func TestRegexTesterTestCases(t *testing.T) {
	result, err := RegexTester(&RegexTesterRequest{
		Pattern: `^a.c$`,
		Input:   TextInput{Data: "abc"},
		TestCases: []RegexTestCase{
			{Name: "正例", Input: "abc", Expect: RegexExpectMatch},
			{Name: "反例", Input: "xyz", Expect: RegexExpectNoMatch},
			{Name: "故意写反", Input: "abc", Expect: RegexExpectNoMatch},
		},
	})
	if err != nil {
		t.Fatalf("匹配失败：%v", err)
	}
	if result.Passed != 2 || result.Failed != 1 {
		t.Fatalf("通过/失败 = %d/%d，期望 2/1", result.Passed, result.Failed)
	}
	if len(result.Cases) != 3 {
		t.Fatalf("用例结果条数 = %d，期望 3", len(result.Cases))
	}
	if !result.Cases[0].Matched || !result.Cases[0].Passed {
		t.Errorf("正例结果 = %+v", result.Cases[0])
	}
	if result.Cases[1].Matched || !result.Cases[1].Passed {
		t.Errorf("反例结果 = %+v", result.Cases[1])
	}
	if !result.Cases[2].Matched || result.Cases[2].Passed {
		t.Errorf("写反的用例应失败，实际 %+v", result.Cases[2])
	}
	if result.Cases[0].Line != 1 || result.Cases[0].Column != 1 {
		t.Errorf("正例行列 = %d:%d，期望 1:1", result.Cases[0].Line, result.Cases[0].Column)
	}
}

// TestRegexTesterCaseFallsBackToInput 断言用例未填输入时回落到主输入。
func TestRegexTesterCaseFallsBackToInput(t *testing.T) {
	result, err := RegexTester(&RegexTesterRequest{
		Pattern:   `\d+`,
		Input:     TextInput{Data: "x1"},
		TestCases: []RegexTestCase{{Name: "沿用主输入", Expect: RegexExpectMatch}},
	})
	if err != nil {
		t.Fatalf("匹配失败：%v", err)
	}
	if result.Cases[0].Input != "x1" {
		t.Errorf("用例输入 = %q，期望回落到主输入", result.Cases[0].Input)
	}
	if !result.Cases[0].Passed {
		t.Errorf("用例结果 = %+v", result.Cases[0])
	}
}

// TestRegexTesterUnicodeColumn 断言列号按字符计数。
func TestRegexTesterUnicodeColumn(t *testing.T) {
	result, err := RegexTester(&RegexTesterRequest{
		Pattern: `abc`,
		Input:   TextInput{Data: "中文abc"},
	})
	if err != nil {
		t.Fatalf("匹配失败：%v", err)
	}
	if result.Matches[0].Index != 6 {
		t.Errorf("字节偏移 = %d，期望 6", result.Matches[0].Index)
	}
	if result.Matches[0].Column != 3 {
		t.Errorf("字符列 = %d，期望 3", result.Matches[0].Column)
	}
}

// TestRegexTesterTruncate 断言结果按上限截断。
func TestRegexTesterTruncate(t *testing.T) {
	result, err := RegexTester(&RegexTesterRequest{
		Pattern:    "a",
		Input:      TextInput{Data: "aaaa"},
		MaxMatches: 2,
	})
	if err != nil {
		t.Fatalf("匹配失败：%v", err)
	}
	if result.Count != 2 {
		t.Fatalf("匹配数 = %d，期望 2", result.Count)
	}
	if !result.Truncated {
		t.Error("期望 truncated 为真")
	}
}

// TestRegexTesterMissingInput 断言缺少输入时报 MISSING_FIELD。
func TestRegexTesterMissingInput(t *testing.T) {
	_, err := RegexTester(&RegexTesterRequest{
		Pattern: "a",
	})
	assertCode(t, err, toolerr.CodeMissingField)
}

// TestRegexTesterUnknownFlag 断言未知标志报 INVALID_FIELD。
func TestRegexTesterUnknownFlag(t *testing.T) {
	_, err := RegexTester(&RegexTesterRequest{
		Pattern: "a",
		Flags:   []string{"z"},
		Input:   TextInput{Data: "abc"},
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestRegexTesterPatternTooLarge 断言表达式超长被拒。
func TestRegexTesterPatternTooLarge(t *testing.T) {
	_, err := RegexTester(&RegexTesterRequest{
		Pattern: strings.Repeat("a", maxRegexPatternBytes+1),
		Input:   TextInput{Data: "abc"},
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestRegexTesterTooManyCases 断言用例条数超限。
func TestRegexTesterTooManyCases(t *testing.T) {
	cases := make([]RegexTestCase, maxRegexTestCases+1)
	for i := range cases {
		cases[i] = RegexTestCase{Expect: RegexExpectMatch}
	}
	_, err := RegexTester(&RegexTesterRequest{
		Pattern:   "a",
		Input:     TextInput{Data: "abc"},
		TestCases: cases,
	})
	assertCode(t, err, toolerr.CodeTooManyItems)
}

// TestRegexTesterInvalidExpect 断言期望值只接受枚举。
func TestRegexTesterInvalidExpect(t *testing.T) {
	_, err := RegexTester(&RegexTesterRequest{
		Pattern:   "a",
		Input:     TextInput{Data: "abc"},
		TestCases: []RegexTestCase{{Input: "abc", Expect: "maybe"}},
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestRegexTesterCaseInputTooLarge 断言单条用例输入超限。
func TestRegexTesterCaseInputTooLarge(t *testing.T) {
	_, err := RegexTester(&RegexTesterRequest{
		Pattern: "a",
		Input:   TextInput{Data: "abc"},
		TestCases: []RegexTestCase{{
			Input:  strings.Repeat("a", maxRegexCaseInputBytes+1),
			Expect: RegexExpectMatch,
		}},
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// hasNoteCode 报告说明列表是否含指定码。
func hasNoteCode(notes []RegexDialectNote, code string) bool {
	for _, note := range notes {
		if note.Code == code {
			return true
		}
	}
	return false
}

// assertCode 断言错误的错误码。
func assertCode(t *testing.T, err error, want toolerr.Code) {
	t.Helper()
	if err == nil {
		t.Fatalf("期望错误 %s，实际无错误", want)
	}
	toolErr, ok := err.(*toolerr.Error)
	if !ok {
		t.Fatalf("期望 *toolerr.Error，实际 %T", err)
	}
	if toolErr.Code != want {
		t.Errorf("错误码 = %s，期望 %s", toolErr.Code, want)
	}
}
