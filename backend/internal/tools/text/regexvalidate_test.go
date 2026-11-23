package text

import (
	"strings"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestRegexValidateValid 断言合法表达式通过校验。
func TestRegexValidateValid(t *testing.T) {
	result, err := RegexValidate(t.Context(), &RegexValidateRequest{
		Pattern: `^\d{3}-\d{4}$`,
	})
	if err != nil {
		t.Fatalf("校验失败：%v", err)
	}
	data := result.Data.(RegexValidateResult)
	if !data.Valid {
		t.Error("合法表达式 valid 应为 true")
	}
	if data.Dialect != RegexDialect {
		t.Errorf("方言 = %q，期望 %q", data.Dialect, RegexDialect)
	}
	if data.Error != nil {
		t.Errorf("合法表达式不应带错误，实际 %+v", data.Error)
	}
}

// TestRegexValidateExtendedFlag 断言扩展模式可用。
//
// 回归：旧实现把 `x` 当成内联标志拼成 `(?x)`，而 RE2 **不支持** `(?x)`，
// 导致勾选「忽略空白与注释」后任何表达式都校验失败。
func TestRegexValidateExtendedFlag(t *testing.T) {
	result, err := RegexValidate(t.Context(), &RegexValidateRequest{
		Pattern: `a b  # 注释`,
		Flags:   []string{RegexFlagExtended},
	})
	if err != nil {
		t.Fatalf("校验失败：%v", err)
	}
	data := result.Data.(RegexValidateResult)
	if !data.Valid {
		t.Fatalf("扩展模式应合法，实际错误 %+v", data.Error)
	}
	if len(data.Flags) != 1 || data.Flags[0] != RegexFlagExtended {
		t.Errorf("生效标志 = %v，期望 [x]", data.Flags)
	}
}

// TestRegexValidateInvalid 断言非法表达式返回稳定码与数值位置。
func TestRegexValidateInvalid(t *testing.T) {
	result, err := RegexValidate(t.Context(), &RegexValidateRequest{
		Pattern: `([a-z`,
	})
	if err != nil {
		t.Fatalf("校验失败：%v", err)
	}
	data := result.Data.(RegexValidateResult)
	if data.Valid {
		t.Error("非法表达式 valid 应为 false")
	}
	if data.Error == nil {
		t.Fatal("非法表达式应给出错误信息")
	}
	if data.Error.MessageCode == "" {
		t.Error("应给出稳定错误码")
	}
	if strings.ContainsAny(data.Error.MessageCode, "（），。") {
		t.Errorf("错误码不应含散文：%q", data.Error.MessageCode)
	}
	if data.Error.Offset >= 0 && data.Error.Position == nil {
		t.Errorf("偏移 %d 应换算出数值位置", data.Error.Offset)
	}
	if data.Error.Position != nil {
		if data.Error.Position.Line < 1 || data.Error.Position.Column < 1 {
			t.Errorf("位置 = %+v，行列应从 1 开始", data.Error.Position)
		}
	}
}

// TestRegexValidateSuggestionsAreCodes 断言建议只回稳定码与优先级。
func TestRegexValidateSuggestionsAreCodes(t *testing.T) {
	result, err := RegexValidate(t.Context(), &RegexValidateRequest{
		Pattern: `(a`,
	})
	if err != nil {
		t.Fatalf("校验失败：%v", err)
	}
	data := result.Data.(RegexValidateResult)
	found := false
	for _, suggestion := range data.Suggestions {
		if suggestion.Code == "" {
			t.Fatal("建议应带稳定码")
		}
		if suggestion.Priority == "" {
			t.Errorf("建议 %s 应带优先级", suggestion.Code)
		}
		if suggestion.Code == RegexSuggestionUnbalancedParen {
			found = true
		}
	}
	if !found {
		t.Errorf("应给出 %s 建议，实际 %+v", RegexSuggestionUnbalancedParen, data.Suggestions)
	}
}

// TestRegexValidateCaptureGroups 断言捕获组数量。
func TestRegexValidateCaptureGroups(t *testing.T) {
	result, err := RegexValidate(t.Context(), &RegexValidateRequest{
		Pattern: `(\w+)@(\w+)`,
	})
	if err != nil {
		t.Fatalf("校验失败：%v", err)
	}
	data := result.Data.(RegexValidateResult)
	if data.CaptureGroups != 2 {
		t.Errorf("捕获组数 = %d，期望 2", data.CaptureGroups)
	}
}

// TestRegexValidatePatternTooLarge 断言表达式超过 64 KiB 被拒。
func TestRegexValidatePatternTooLarge(t *testing.T) {
	_, err := RegexValidate(t.Context(), &RegexValidateRequest{
		Pattern: strings.Repeat("a", maxRegexPatternBytes+1),
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestRegexValidateMissingPattern 断言缺少模式返回 MISSING_FIELD。
func TestRegexValidateMissingPattern(t *testing.T) {
	_, err := RegexValidate(t.Context(), &RegexValidateRequest{})
	assertCode(t, err, toolerr.CodeMissingField)
}

// TestRegexValidateUnknownFlag 断言未知标志返回 INVALID_FIELD。
func TestRegexValidateUnknownFlag(t *testing.T) {
	_, err := RegexValidate(t.Context(), &RegexValidateRequest{
		Pattern: "abc",
		Flags:   []string{"z"},
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}
