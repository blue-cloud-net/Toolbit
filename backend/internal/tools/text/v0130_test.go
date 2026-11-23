package text

import (
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// diffResult 跑一次文本对比并返回结果。
func diffResult(t *testing.T, req *TextDiffRequest) TextDiffResult {
	t.Helper()
	result, err := TextDiff(t.Context(), req)
	if err != nil {
		t.Fatalf("对比失败：%v", err)
	}
	data, ok := result.Data.(TextDiffResult)
	if !ok {
		t.Fatalf("响应类型异常：%T", result.Data)
	}
	return data
}

// TestTextDiffIgnoreWhitespaceOnlyTrailing 断言忽略行尾空白**只**作用于行尾。
//
// 行首空白仍算差异：把整行缩进改掉通常是真实改动。
func TestTextDiffIgnoreWhitespaceOnlyTrailing(t *testing.T) {
	data := diffResult(t, &TextDiffRequest{
		Mode:             DiffModeText,
		Left:             DiffInput{Data: "a  \nb\n"},
		Right:            DiffInput{Data: "a\nb\n"},
		IgnoreWhitespace: true,
	})
	if !data.Identical {
		t.Error("仅行尾空白不同时，identical 应为 true")
	}

	data = diffResult(t, &TextDiffRequest{
		Mode:             DiffModeText,
		Left:             DiffInput{Data: "  a\nb\n"},
		Right:            DiffInput{Data: "a\nb\n"},
		IgnoreWhitespace: true,
	})
	if data.Identical {
		t.Error("行首空白不同时，identical 应为 false")
	}
}

// TestTextDiffIgnoreCase 断言忽略大小写后不再报差异。
func TestTextDiffIgnoreCase(t *testing.T) {
	data := diffResult(t, &TextDiffRequest{
		Mode:       DiffModeText,
		Left:       DiffInput{Data: "Hello\nWorld\n"},
		Right:      DiffInput{Data: "hello\nworld\n"},
		IgnoreCase: true,
	})
	if !data.Identical {
		t.Error("忽略大小写后 identical 应为 true")
	}
}

// TestTextDiffIgnoreBlankLinesKeepsLineNumbers 断言忽略空行不错位行号。
func TestTextDiffIgnoreBlankLinesKeepsLineNumbers(t *testing.T) {
	data := diffResult(t, &TextDiffRequest{
		Mode:             DiffModeText,
		Left:             DiffInput{Data: "a\n\nb\n"},
		Right:            DiffInput{Data: "a\nb\n"},
		IgnoreBlankLines: true,
	})
	if !data.Identical {
		t.Error("忽略空行后 identical 应为 true")
	}
	if len(data.Lines) != 2 {
		t.Fatalf("行数 = %d，期望 2", len(data.Lines))
	}
	if data.Lines[1].LeftLineNum != 3 || data.Lines[1].RightLineNum != 2 {
		t.Errorf("第二行行号 = %d/%d，期望 3/2", data.Lines[1].LeftLineNum, data.Lines[1].RightLineNum)
	}
}

// TestTextDiffAppliedIgnoreReceipt 断言服务端回显实际生效的忽略规则。
func TestTextDiffAppliedIgnoreReceipt(t *testing.T) {
	data := diffResult(t, &TextDiffRequest{
		Mode:             DiffModeText,
		Left:             DiffInput{Data: "a\n"},
		Right:            DiffInput{Data: "a\n"},
		IgnoreWhitespace: true,
		IgnoreCase:       true,
	})
	want := []string{DiffIgnoreWhitespace, DiffIgnoreCase}
	if len(data.AppliedIgnore) != len(want) {
		t.Fatalf("回执 = %v，期望 %v", data.AppliedIgnore, want)
	}
	for i, code := range want {
		if data.AppliedIgnore[i] != code {
			t.Errorf("回执[%d] = %q，期望 %q", i, data.AppliedIgnore[i], code)
		}
	}
}

// TestTextDiffJSONModeIgnoresLineRules 断言 JSON 模式不套用行级忽略规则。
func TestTextDiffJSONModeIgnoresLineRules(t *testing.T) {
	data := diffResult(t, &TextDiffRequest{
		Mode:             DiffModeJSON,
		Left:             DiffInput{Data: `{"a":1}`},
		Right:            DiffInput{Data: `{"a":2}`},
		IgnoreWhitespace: true,
		IgnoreCase:       true,
	})
	if len(data.AppliedIgnore) != 0 {
		t.Errorf("JSON 模式回执 = %v，期望空", data.AppliedIgnore)
	}
}

// TestTextDiffBuildsHunks 断言按上下文行数切出差异块并统计省略行。
func TestTextDiffBuildsHunks(t *testing.T) {
	left := "l1\nl2\nl3\nl4\nl5\nl6\nl7\nl8\nl9\nl10\n"
	right := "l1\nl2\nl3\nl4\nX5\nl6\nl7\nl8\nl9\nl10\n"
	data := diffResult(t, &TextDiffRequest{
		Mode:         DiffModeText,
		Left:         DiffInput{Data: left},
		Right:        DiffInput{Data: right},
		ContextLines: 1,
	})
	if data.Stat.Hunks != 1 {
		t.Fatalf("差异块数 = %d，期望 1", data.Stat.Hunks)
	}
	if len(data.Hunks) != 1 {
		t.Fatalf("差异块 = %d 个，期望 1", len(data.Hunks))
	}
	hunk := data.Hunks[0]
	if len(hunk.Lines) != 4 {
		t.Errorf("块内行数 = %d，期望 4（1 行上下文 + 删除 + 新增 + 1 行上下文）", len(hunk.Lines))
	}
	if hunk.LeftStart != 4 || hunk.RightStart != 4 {
		t.Errorf("块起始行号 = %d/%d，期望 4/4", hunk.LeftStart, hunk.RightStart)
	}
	if data.OmittedLines != 7 {
		t.Errorf("省略行数 = %d，期望 7", data.OmittedLines)
	}
}

// TestTextDiffHunksMergeNearbyChanges 断言相邻变更合并为一个块。
func TestTextDiffHunksMergeNearbyChanges(t *testing.T) {
	left := "a\nb\nc\n"
	right := "A\nB\nc\n"
	data := diffResult(t, &TextDiffRequest{
		Mode:         DiffModeText,
		Left:         DiffInput{Data: left},
		Right:        DiffInput{Data: right},
		ContextLines: 1,
	})
	if len(data.Hunks) != 1 {
		t.Fatalf("差异块 = %d 个，期望 1（相邻变更应合并）", len(data.Hunks))
	}
	if data.Stat.Hunks != 1 {
		t.Errorf("统计差异块数 = %d，期望 1", data.Stat.Hunks)
	}
}

// TestTextDiffEmptySideKeepsAllAdds 断言一侧为空时不报错且全部记为新增。
func TestTextDiffEmptySideKeepsAllAdds(t *testing.T) {
	data := diffResult(t, &TextDiffRequest{
		Mode:  DiffModeText,
		Left:  DiffInput{Data: ""},
		Right: DiffInput{Data: "a\nb\n"},
	})
	if data.Identical {
		t.Error("一侧为空时 identical 应为 false")
	}
	if data.Stat.Added != 2 || data.Stat.Removed != 0 {
		t.Errorf("增删行数 = %d/%d，期望 2/0", data.Stat.Added, data.Stat.Removed)
	}
}

// TestTextDiffContextLinesOutOfRange 断言上下文行数越界返回 INVALID_FIELD。
func TestTextDiffContextLinesOutOfRange(t *testing.T) {
	_, err := TextDiff(t.Context(), &TextDiffRequest{
		Mode:         DiffModeText,
		Left:         DiffInput{Data: "a\n"},
		Right:        DiffInput{Data: "b\n"},
		ContextLines: 101,
	})
	if err == nil {
		t.Fatal("上下文行数越界时应报错")
	}
	toolErr := toolerr.From(err)
	if toolErr == nil || toolErr.Code != toolerr.CodeInvalidField {
		t.Fatalf("错误码 = %v，期望 INVALID_FIELD", err)
	}
}
