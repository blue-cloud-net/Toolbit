package text

import (
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestRegexBuildBasic 断言基础片段拼装。
func TestRegexBuildBasic(t *testing.T) {
	result, err := RegexBuild(t.Context(), &RegexBuildRequest{
		Parts: []string{RegexPartDigits, RegexPartHyphen, RegexPartDigits},
	})
	data := result.Data.(RegexBuildResult)
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	if !data.Valid {
		t.Error("生成的表达式应合法")
	}
	if data.Pattern == "" {
		t.Error("应给出表达式")
	}
	if len(data.Explanation) == 0 {
		t.Error("应给出逐段释义")
	}
	if data.Dialect != RegexDialect {
		t.Errorf("方言 = %q，期望 %q", data.Dialect, RegexDialect)
	}
	for _, item := range data.Explanation {
		if item.Code != RegexPartMeaningCode {
			t.Errorf("释义 %s 的码 = %q，期望 %q", item.Part, item.Code, RegexPartMeaningCode)
		}
		if item.Params["part"] != item.Part {
			t.Errorf("释义 %s 的参数 = %+v", item.Part, item.Params)
		}
	}
}

// TestRegexBuildDialectNotes 断言生成结果也带方言说明。
func TestRegexBuildDialectNotes(t *testing.T) {
	result, err := RegexBuild(t.Context(), &RegexBuildRequest{
		Parts:    []string{RegexPartDigits},
		Anchored: true,
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	data := result.Data.(RegexBuildResult)
	if len(data.DialectNotes) == 0 {
		t.Fatalf("锚定结果应命中文言说明，实际 %+v", data.DialectNotes)
	}
	if !hasNoteCode(data.DialectNotes, RegexNoteDollarEnd) {
		t.Errorf("锚定结果应含 dollarEnd 说明，实际 %+v", data.DialectNotes)
	}
}

// TestRegexBuildEmpty 断言未选部件时返回稳定错误码。
func TestRegexBuildEmpty(t *testing.T) {
	result, err := RegexBuild(t.Context(), &RegexBuildRequest{})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	data := result.Data.(RegexBuildResult)
	if data.Valid {
		t.Error("空表达式 valid 应为 false")
	}
	if data.Error == nil || data.Error.MessageCode != "emptyPattern" {
		t.Fatalf("错误 = %+v，期望 emptyPattern", data.Error)
	}
	if data.Error.Position != nil || data.Error.Offset != -1 {
		t.Errorf("空表达式不应有位置，实际 %+v", data.Error)
	}
	if data.Explanation == nil || data.DialectNotes == nil {
		t.Error("空数组字段不应为 null")
	}
}

// TestRegexBuildQuantifier 断言量词生效。
func TestRegexBuildQuantifier(t *testing.T) {
	result, err := RegexBuild(t.Context(), &RegexBuildRequest{
		Parts:      []string{RegexPartLetters},
		Quantifier: &RegexQuantifier{Min: 2, Max: 8},
		Anchored:   true,
	})
	data := result.Data.(RegexBuildResult)
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	if data.Pattern == "" {
		t.Error("应给出表达式")
	}
}

// TestRegexBuildUnknownPart 断言未知片段返回 INVALID_FIELD。
func TestRegexBuildUnknownPart(t *testing.T) {
	_, err := RegexBuild(t.Context(), &RegexBuildRequest{
		Parts: []string{"not-a-part"},
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestRegexBuildInvertedQuantifier 断言量词上下界颠倒被拒。
func TestRegexBuildInvertedQuantifier(t *testing.T) {
	_, err := RegexBuild(t.Context(), &RegexBuildRequest{
		Parts:      []string{RegexPartLetters},
		Quantifier: &RegexQuantifier{Min: 5, Max: 2},
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}
