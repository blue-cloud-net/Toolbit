package credentials

import (
	"context"
	"testing"
)

// TestComplianceLevelReflectsPassRate 覆盖「合规等级只反映规则通过率」。
//
// 等级**不掺入长度**：一条短但全部达标的口令与一条长但全部达标的口令
// 得到同一个等级，避免被误读成抗猜测强度。
func TestComplianceLevelReflectsPassRate(t *testing.T) {
	short, err := PasswordPolicy(context.Background(), &PasswordPolicyRequest{
		Password: "Aa1!aaaa",
		Preset:   PolicyPresetBasic,
	})
	if err != nil {
		t.Fatalf("检查失败：%v", err)
	}
	shortData := short.Data.(PasswordPolicyResult)

	long, err := PasswordPolicy(context.Background(), &PasswordPolicyRequest{
		Password: "Aa1!aaaaaaaaaaaa",
		Preset:   PolicyPresetBasic,
	})
	if err != nil {
		t.Fatalf("检查失败：%v", err)
	}
	longData := long.Data.(PasswordPolicyResult)

	if !shortData.Compliant || !longData.Compliant {
		t.Fatalf("两条口令都应满足 basic 预设：%v / %v",
			shortData.Compliant, longData.Compliant)
	}
	if shortData.ComplianceLevel != longData.ComplianceLevel {
		t.Errorf("合规等级随长度变化 = %q / %q，应只取决于通过率",
			shortData.ComplianceLevel, longData.ComplianceLevel)
	}
	if shortData.ComplianceLevel != ComplianceLevelFull {
		t.Errorf("合规等级 = %q，期望 %q", shortData.ComplianceLevel, ComplianceLevelFull)
	}
}

// TestComplianceNoticeAlwaysPresent 覆盖「响应必须声明合规不等于抗猜测」。
func TestComplianceNoticeAlwaysPresent(t *testing.T) {
	for _, password := range []string{"Aa1!aaaa", "weak", "aaaaaaaaaaaa"} {
		result, err := PasswordPolicy(context.Background(), &PasswordPolicyRequest{
			Password: password,
			Preset:   PolicyPresetMedium,
		})
		if err != nil {
			t.Fatalf("检查失败：%v", err)
		}
		data := result.Data.(PasswordPolicyResult)
		if data.Notice != NoticeComplianceIsNotGuessability {
			t.Errorf("口令 %q 的说明码 = %q，期望 %q",
				password, data.Notice, NoticeComplianceIsNotGuessability)
		}
	}
}

// TestComplianceLevelNeverClaimsStrength 覆盖「本工具只给合规等级」。
//
// 合规的口令拿到的等级是 full（合规等级里的最高档），
// 而不是任何表达「强度」的结论。
func TestComplianceLevelNeverClaimsStrength(t *testing.T) {
	result, err := PasswordPolicy(context.Background(), &PasswordPolicyRequest{
		Password: "Aa1!aaaa",
		Preset:   PolicyPresetBasic,
	})
	if err != nil {
		t.Fatalf("检查失败：%v", err)
	}
	data := result.Data.(PasswordPolicyResult)
	if data.ComplianceLevel != ComplianceLevelFull {
		t.Errorf("合规等级 = %q，期望 %q", data.ComplianceLevel, ComplianceLevelFull)
	}
	// 等级取值只能落在合规等级集合里。
	allowed := map[string]bool{
		ComplianceLevelLow:    true,
		ComplianceLevelMedium: true,
		ComplianceLevelHigh:   true,
		ComplianceLevelFull:   true,
	}
	if !allowed[data.ComplianceLevel] {
		t.Errorf("合规等级 = %q，不在允许集合内", data.ComplianceLevel)
	}
}

// TestObviousWeakPatternStillFails 覆盖「明显的弱模式仍会被规则拦下」。
//
// 「12345678」在 basic 预设下长度够，但含 8 位连续递增字符，
// 因此**不**合规：规则集合能拦住一部分一眼可辨的弱口令。
func TestObviousWeakPatternStillFails(t *testing.T) {
	result, err := PasswordPolicy(context.Background(), &PasswordPolicyRequest{
		Password: "12345678",
		Preset:   PolicyPresetBasic,
	})
	if err != nil {
		t.Fatalf("检查失败：%v", err)
	}
	data := result.Data.(PasswordPolicyResult)
	if data.Compliant {
		t.Error("12345678 不应被判为合规")
	}
	if data.ComplianceLevel == ComplianceLevelFull {
		t.Errorf("合规等级 = %q，不合规时不应为 %q",
			data.ComplianceLevel, ComplianceLevelFull)
	}
}
