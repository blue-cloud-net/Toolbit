package credentials

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// strength 跑一次强度评估。
func strength(t *testing.T, password string, userInputs []string) PasswordStrengthResult {
	t.Helper()
	result, err := PasswordStrength(context.Background(), &PasswordStrengthRequest{
		Password:   password,
		UserInputs: userInputs,
	})
	if err != nil {
		t.Fatalf("评估失败：%v", err)
	}
	return result.Data.(PasswordStrengthResult)
}

// TestPasswordStrengthCommonPasswordIsWeak 覆盖「常见口令必须判为弱」。
func TestPasswordStrengthCommonPasswordIsWeak(t *testing.T) {
	data := strength(t, "123456", nil)
	if data.Score > 1 {
		t.Errorf("分数 = %d，期望 ≤ 1", data.Score)
	}
	if data.Level != StrengthLevelVeryWeak {
		t.Errorf("等级 = %s，期望 %s", data.Level, StrengthLevelVeryWeak)
	}
	if len(data.Warnings) == 0 {
		t.Error("常见口令应给出风险提示")
	}
}

// TestPasswordStrengthRandomStringIsStrong 覆盖「高熵随机串判为强」。
func TestPasswordStrengthRandomStringIsStrong(t *testing.T) {
	data := strength(t, "Xk9#mQ2$vL7@pR4w", nil)
	if data.Score < 3 {
		t.Errorf("分数 = %d，期望 ≥ 3", data.Score)
	}
	if data.Level != StrengthLevelVeryStrong {
		t.Errorf("等级 = %s，期望 %s", data.Level, StrengthLevelVeryStrong)
	}
}

// TestPasswordStrengthDetectsDictionaryPattern 覆盖「命中常见口令词典」。
func TestPasswordStrengthDetectsDictionaryPattern(t *testing.T) {
	data := strength(t, "p@ssw0rd", nil)
	found := false
	for _, p := range data.Patterns {
		if p.Type == "dictionary" {
			found = true
			if p.Dictionary == "" {
				t.Error("词典匹配应给出词典名")
			}
		}
	}
	if !found {
		t.Fatalf("未识别出词典匹配：%+v", data.Patterns)
	}
}

// TestPasswordStrengthDoesNotLeakPassword 覆盖「响应里不得出现口令原文」。
func TestPasswordStrengthDoesNotLeakPassword(t *testing.T) {
	const secret = "Tr0ub4dor&3"
	data := strength(t, secret, nil)
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("序列化失败：%v", err)
	}
	if strings.Contains(string(raw), secret) {
		t.Errorf("响应中出现了口令原文：%s", string(raw))
	}
}

// TestPasswordStrengthUsesStableCodes 覆盖「提示与建议只用稳定码」。
func TestPasswordStrengthUsesStableCodes(t *testing.T) {
	valid := map[string]bool{strengthGenericAdviceCode: true}
	for _, code := range strengthFeedbackCodes {
		valid[code] = true
	}
	data := strength(t, "123456", nil)
	for _, code := range append(append([]string{}, data.Warnings...), data.Suggestions...) {
		if code == "" {
			t.Error("不应出现空码")
		}
		if strings.ContainsAny(code, " \t\n") {
			t.Errorf("稳定码不应含空白：%q", code)
		}
		if !valid[code] {
			t.Errorf("出现未登记的码：%q", code)
		}
	}
}

// TestPasswordStrengthModelInfo 覆盖「模型信息随响应给出」。
func TestPasswordStrengthModelInfo(t *testing.T) {
	data := strength(t, "whatever", nil)
	if data.Model.Name != "zxcvbn" {
		t.Errorf("模型名 = %s", data.Model.Name)
	}
	if data.Model.Version == "" {
		t.Error("模型版本不应为空")
	}
	if len(data.Model.Languages) == 0 {
		t.Error("应标明模型覆盖的语言")
	}
	if len(data.Model.Limitations) == 0 {
		t.Error("应标明模型的已知局限")
	}
}

// TestPasswordStrengthScenarios 覆盖「破解场景假设」。
func TestPasswordStrengthScenarios(t *testing.T) {
	data := strength(t, "123456", nil)
	if len(data.Scenarios) == 0 {
		t.Fatal("应给出破解场景")
	}
	for _, s := range data.Scenarios {
		if s.ID == "" {
			t.Error("场景标识不应为空")
		}
		if s.GuessesPerSecond <= 0 {
			t.Errorf("场景 %s 的速率应大于 0", s.ID)
		}
	}
}

// TestPasswordStrengthUserInputsPenalize 覆盖「附加词会加重惩罚」。
func TestPasswordStrengthUserInputsPenalize(t *testing.T) {
	plain := strength(t, "acme2024pass", nil)
	withInput := strength(t, "acme2024pass", []string{"acme"})
	if withInput.GuessesLog10 > plain.GuessesLog10 {
		t.Errorf("附加词后猜测量级反而变大：%v → %v",
			plain.GuessesLog10, withInput.GuessesLog10)
	}
}

// TestPasswordStrengthRejectsInvalidInput 覆盖参数校验。
func TestPasswordStrengthRejectsInvalidInput(t *testing.T) {
	cases := []struct {
		name string
		req  *PasswordStrengthRequest
		code toolerr.Code
	}{
		{"口令为空", &PasswordStrengthRequest{}, toolerr.CodeMissingField},
		{"口令过长", &PasswordStrengthRequest{Password: strings.Repeat("a", MaxStrengthPasswordLength+1)}, toolerr.CodeInvalidField},
		{"附加词过多", &PasswordStrengthRequest{Password: "x", UserInputs: make([]string, MaxStrengthUserInputs+1)}, toolerr.CodeInvalidField},
		{"附加词过长", &PasswordStrengthRequest{Password: "x", UserInputs: []string{strings.Repeat("a", MaxStrengthUserInputLength+1)}}, toolerr.CodeInvalidField},
		{"附加词为空", &PasswordStrengthRequest{Password: "x", UserInputs: []string{""}}, toolerr.CodeInvalidField},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := PasswordStrength(context.Background(), c.req)
			var toolErr *toolerr.Error
			if !errors.As(err, &toolErr) {
				t.Fatalf("期望工具错误，实际 %v", err)
			}
			if toolErr.Code != c.code {
				t.Errorf("错误码 = %s，期望 %s", toolErr.Code, c.code)
			}
		})
	}
}

// TestPasswordStrengthIsFast 覆盖「长口令的评估耗时」。
func TestPasswordStrengthIsFast(t *testing.T) {
	password := strings.Repeat("Xk9#mQ2$vL7@pR4w", 8)
	start := time.Now()
	strength(t, password, nil)
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Errorf("评估耗时 = %v，期望 < 500ms", elapsed)
	}
}
