package text

import (
	"context"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestRegexExtendedFlagWorks 覆盖「正则工具公开的 x 标志在 Go 正则引擎中
// 不可用」：勾选扩展模式后表达式必须能编译并匹配。
func TestRegexExtendedFlagWorks(t *testing.T) {
	result, err := RegexTester(&RegexTesterRequest{
		Pattern: "a b c", // 扩展模式下忽略空白
		Input:   TextInput{Data: "abc"},
		Flags:   []string{RegexFlagExtended},
	})
	if err != nil {
		t.Fatalf("扩展模式编译失败：%v", err)
	}
	if result.Count != 1 {
		t.Errorf("匹配数 = %d，期望 1", result.Count)
	}
}

// TestRegexExtendedIgnoresComment 覆盖扩展模式的 # 注释语义。
func TestRegexExtendedIgnoresComment(t *testing.T) {
	result, err := RegexTester(&RegexTesterRequest{
		Pattern: "a b # 这是注释\nc",
		Input:   TextInput{Data: "abc"},
		Flags:   []string{RegexFlagExtended},
	})
	if err != nil {
		t.Fatalf("扩展模式编译失败：%v", err)
	}
	if result.Count != 1 {
		t.Errorf("匹配数 = %d，期望 1", result.Count)
	}
}

// TestRegexExtendedKeepsClassWhitespace 覆盖字符类里的空白必须保留。
func TestRegexExtendedKeepsClassWhitespace(t *testing.T) {
	result, err := RegexTester(&RegexTesterRequest{
		Pattern: "[a b]c",
		Input:   TextInput{Data: " c"},
		Flags:   []string{RegexFlagExtended},
	})
	if err != nil {
		t.Fatalf("扩展模式编译失败：%v", err)
	}
	if result.Count != 1 {
		t.Error("字符类里的空格应被保留")
	}
}

// TestEverySupportedFlagHasAWorkingCase 覆盖「支持列表中的每个标志都有正例」。
func TestEverySupportedFlagHasAWorkingCase(t *testing.T) {
	cases := map[string]struct {
		pattern string
		input   string
	}{
		RegexFlagIgnoreCase: {pattern: "ABC", input: "abc"},
		RegexFlagMultiline:  {pattern: "^b$", input: "a\nb"},
		RegexFlagDotAll:     {pattern: "a.b", input: "a\nb"},
		RegexFlagExtended:   {pattern: "a b", input: "ab"},
	}
	for _, flag := range RegexFlags() {
		tc, ok := cases[flag]
		if !ok {
			t.Errorf("标志 %q 没有对应的正例", flag)
			continue
		}
		result, err := RegexTester(&RegexTesterRequest{
			Pattern: tc.pattern,
			Input:   TextInput{Data: tc.input},
			Flags:   []string{flag},
		})
		if err != nil {
			t.Errorf("标志 %q 编译失败：%v", flag, err)
			continue
		}
		if result.Count == 0 {
			t.Errorf("标志 %q 未匹配到结果", flag)
		}
	}
}

// TestJSONDiffDetectsTypeChanges 覆盖「JSON 差异对比把不同类型的标量判为相同」。
func TestJSONDiffDetectsTypeChanges(t *testing.T) {
	cases := []struct {
		name  string
		left  string
		right string
	}{
		{"数字与字符串", `{"v":1}`, `{"v":"1"}`},
		{"布尔与字符串", `{"v":true}`, `{"v":"true"}`},
		{"null 与字符串", `{"v":null}`, `{"v":"null"}`},
	}
	for _, tc := range cases {
		result, err := TextDiff(context.Background(), &TextDiffRequest{
			Mode:  DiffModeJSON,
			Left:  DiffInput{Data: tc.left},
			Right: DiffInput{Data: tc.right},
		})
		if err != nil {
			t.Fatalf("%s：对比失败：%v", tc.name, err)
		}
		data := result.Data.(TextDiffResult)
		if data.Identical {
			t.Errorf("%s：应报告差异", tc.name)
		}
		if len(data.Changes) == 0 {
			t.Errorf("%s：应产生一条 update 变更", tc.name)
		}
	}
}

// TestJSONDiffNumberEquivalence 覆盖「数值表示 1 与 1.0 的策略明确」：
// 同一数值只是写法不同，不算差异。
func TestJSONDiffNumberEquivalence(t *testing.T) {
	result, err := TextDiff(context.Background(), &TextDiffRequest{
		Mode:  DiffModeJSON,
		Left:  DiffInput{Data: `{"v":1}`},
		Right: DiffInput{Data: `{"v":1.0}`},
	})
	if err != nil {
		t.Fatalf("对比失败：%v", err)
	}
	data := result.Data.(TextDiffResult)
	if !data.Identical {
		t.Errorf("1 与 1.0 应视为同一个数值：%+v", data.Changes)
	}
}

// TestJSONDiffRejectsTrailingJSON 覆盖「嵌入 JSON 只读取首个值」。
func TestJSONDiffRejectsTrailingJSON(t *testing.T) {
	_, err := TextDiff(context.Background(), &TextDiffRequest{
		Mode:  DiffModeJSON,
		Left:  DiffInput{Data: `{"a":1} garbage`},
		Right: DiffInput{Data: `{"a":1}`},
	})
	if err == nil {
		t.Fatal("尾随内容应被拒绝")
	}
	toolErr, ok := err.(*toolerr.Error)
	if !ok {
		t.Fatalf("期望 *toolerr.Error，实际 %T", err)
	}
	if toolErr.Code != toolerr.CodeInvalidField {
		t.Errorf("错误码 = %s，期望 %s", toolErr.Code, toolerr.CodeInvalidField)
	}
}
