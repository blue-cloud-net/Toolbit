package encoding

import (
	"errors"
	"strings"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// assertIDNCode 断言错误码。
func assertIDNCode(t *testing.T, err error, code toolerr.Code) {
	t.Helper()
	if err == nil {
		t.Fatalf("期望错误 %s，实际为 nil", code)
	}
	var toolErr *toolerr.Error
	if !errors.As(err, &toolErr) {
		t.Fatalf("期望 *toolerr.Error，实际为 %T", err)
	}
	if toolErr.Code != code {
		t.Errorf("错误码 = %s，期望 %s", toolErr.Code, code)
	}
}

// idnFindings 收集结果里的问题代码。
func idnFindings(result IDNConvertResult) []string {
	out := make([]string, 0, len(result.Findings))
	for _, finding := range result.Findings {
		out = append(out, finding.Code)
	}
	return out
}

// TestIDNConvertToASCII 断言 Unicode 域名转成 Punycode。
func TestIDNConvertToASCII(t *testing.T) {
	result, err := IDNConvert(t.Context(), &IDNConvertRequest{
		Input: "bücher.example.com",
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	data := result.Data.(IDNConvertResult)
	if data.Direction != IDNDirectionToASCII {
		t.Errorf("方向 = %q，期望 %s", data.Direction, IDNDirectionToASCII)
	}
	if data.Output != "xn--bcher-kva.example.com" {
		t.Errorf("输出 = %q，期望 xn--bcher-kva.example.com", data.Output)
	}
	if len(data.Labels) != 3 {
		t.Fatalf("标签数 = %d，期望 3", len(data.Labels))
	}
	if !data.Labels[0].Changed {
		t.Error("首个标签应标记为已转换")
	}
	if data.Labels[0].Unicode != "bücher" {
		t.Errorf("Unicode 形式 = %q，期望 bücher", data.Labels[0].Unicode)
	}
	if len(data.Labels[0].Scripts) != 1 || data.Labels[0].Scripts[0] != "Latin" {
		t.Errorf("书写系统 = %v，期望 [Latin]", data.Labels[0].Scripts)
	}
}

// TestIDNConvertToUnicode 断言 Punycode 还原成 Unicode。
func TestIDNConvertToUnicode(t *testing.T) {
	result, err := IDNConvert(t.Context(), &IDNConvertRequest{
		Input: "xn--bcher-kva.example.com",
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	data := result.Data.(IDNConvertResult)
	if data.Direction != IDNDirectionToUnicode {
		t.Errorf("方向 = %q，期望 %s", data.Direction, IDNDirectionToUnicode)
	}
	if data.Output != "bücher.example.com" {
		t.Errorf("输出 = %q，期望 bücher.example.com", data.Output)
	}
	if !data.Valid {
		t.Errorf("合法域名应可用，发现 %v", idnFindings(data))
	}
}

// TestIDNConvertTransitionalDiffers 断言过渡映射与非过渡映射结果不同。
func TestIDNConvertTransitionalDiffers(t *testing.T) {
	nonTransitional, err := IDNConvert(t.Context(), &IDNConvertRequest{
		Input:   "faß.de",
		Profile: IDNProfileUTS46,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	transitional, err := IDNConvert(t.Context(), &IDNConvertRequest{
		Input:   "faß.de",
		Profile: IDNProfileTransitional,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	nonData := nonTransitional.Data.(IDNConvertResult)
	transData := transitional.Data.(IDNConvertResult)
	if nonData.Output == transData.Output {
		t.Errorf("两种映射结果应不同：%q", nonData.Output)
	}
	if !strings.HasPrefix(transData.Output, "fass") {
		t.Errorf("过渡映射输出 = %q，期望以 fass 开头", transData.Output)
	}
}

// TestIDNConvertRejectsInvalidLabel 断言非法标签被拒绝。
func TestIDNConvertRejectsInvalidLabel(t *testing.T) {
	result, err := IDNConvert(t.Context(), &IDNConvertRequest{
		Input: "xn--a.example.com",
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	data := result.Data.(IDNConvertResult)
	if data.Valid {
		t.Error("非法 A-label 应判为不可用")
	}
	if !idnContains(idnFindings(data), "invalid-label") {
		t.Errorf("问题 = %v，期望包含 invalid-label", idnFindings(data))
	}
}

// TestIDNConvertDetectsDoubleEncoding 断言双重编码被提示。
func TestIDNConvertDetectsDoubleEncoding(t *testing.T) {
	result, err := IDNConvert(t.Context(), &IDNConvertRequest{
		Input: "xn--xn--bcher-kva.example.com",
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	data := result.Data.(IDNConvertResult)
	if !idnContains(idnFindings(data), "double-encoded") {
		t.Errorf("问题 = %v，期望包含 double-encoded", idnFindings(data))
	}
}

// TestIDNConvertDetectsMixedScripts 断言脚本混用被提示。
func TestIDNConvertDetectsMixedScripts(t *testing.T) {
	result, err := IDNConvert(t.Context(), &IDNConvertRequest{
		Input: "аpple.com",
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	data := result.Data.(IDNConvertResult)
	if !idnContains(idnFindings(data), "mixed-scripts") {
		t.Errorf("问题 = %v，期望包含 mixed-scripts", idnFindings(data))
	}
}

// TestIDNConvertAllowsJapaneseCombination 断言日文组合不算混用。
func TestIDNConvertAllowsJapaneseCombination(t *testing.T) {
	result, err := IDNConvert(t.Context(), &IDNConvertRequest{
		Input: "日本語.jp",
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	data := result.Data.(IDNConvertResult)
	if idnContains(idnFindings(data), "mixed-scripts") {
		t.Errorf("日文组合不应判为混用：%v", idnFindings(data))
	}
}

// TestIDNConvertNormalizesSeparators 断言 Unicode 分隔符被归一。
func TestIDNConvertNormalizesSeparators(t *testing.T) {
	result, err := IDNConvert(t.Context(), &IDNConvertRequest{
		Input: "bücher。example。com",
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	data := result.Data.(IDNConvertResult)
	if data.Output != "xn--bcher-kva.example.com" {
		t.Errorf("输出 = %q，期望 xn--bcher-kva.example.com", data.Output)
	}
}

// TestIDNConvertRejectsEmptyInput 断言空输入被拒绝。
func TestIDNConvertRejectsEmptyInput(t *testing.T) {
	_, err := IDNConvert(t.Context(), &IDNConvertRequest{Input: "   "})
	assertIDNCode(t, err, toolerr.CodeMissingField)
}

// TestIDNConvertRejectsControlCharacter 断言控制字符被拒绝。
func TestIDNConvertRejectsControlCharacter(t *testing.T) {
	_, err := IDNConvert(t.Context(), &IDNConvertRequest{Input: "a\x00b.com"})
	assertIDNCode(t, err, toolerr.CodeInvalidField)
}

// TestIDNConvertRejectsUnknownOptions 断言未知选项被拒绝。
func TestIDNConvertRejectsUnknownOptions(t *testing.T) {
	_, err := IDNConvert(t.Context(), &IDNConvertRequest{
		Input:     "example.com",
		Direction: "sideways",
	})
	assertIDNCode(t, err, toolerr.CodeInvalidField)

	_, err = IDNConvert(t.Context(), &IDNConvertRequest{
		Input:   "example.com",
		Profile: "idna2003",
	})
	assertIDNCode(t, err, toolerr.CodeInvalidField)
}

// TestIDNConvertDetectsLongLabel 断言超长标签被标记。
func TestIDNConvertDetectsLongLabel(t *testing.T) {
	long := strings.Repeat("a", 64)
	result, err := IDNConvert(t.Context(), &IDNConvertRequest{
		Input: long + ".com",
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	data := result.Data.(IDNConvertResult)
	if !idnContains(idnFindings(data), "label-too-long") {
		t.Errorf("问题 = %v，期望包含 label-too-long", idnFindings(data))
	}
	if data.Valid {
		t.Error("超长标签应判为不可用")
	}
}

// TestIDNConvertDetectsEmptyLabel 断言空标签被标记。
func TestIDNConvertDetectsEmptyLabel(t *testing.T) {
	result, err := IDNConvert(t.Context(), &IDNConvertRequest{
		Input: "example..com",
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	data := result.Data.(IDNConvertResult)
	if !idnContains(idnFindings(data), "empty-label") {
		t.Errorf("问题 = %v，期望包含 empty-label", idnFindings(data))
	}
}
