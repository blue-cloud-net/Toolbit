package formatting

import (
	"strings"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestFormatConvertRejectsTrailingJSON 覆盖「嵌入 JSON 工具只读取首个值
// 并忽略尾随内容」。
func TestFormatConvertRejectsTrailingJSON(t *testing.T) {
	_, err := FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: `{"a":1} garbage`},
		From:  DataFormatJSON,
		To:    DataFormatYAML,
	})
	assertCode(t, err, toolerr.CodeInvalidJSON)

	_, err = FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: `{"a":1} {"b":2}`},
		From:  DataFormatJSON,
		To:    DataFormatYAML,
	})
	assertCode(t, err, toolerr.CodeInvalidJSON)
}

// TestFormatConvertAcceptsTrailingWhitespace 覆盖「末尾空白合法」。
func TestFormatConvertAcceptsTrailingWhitespace(t *testing.T) {
	result, err := FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: "{\"a\":1}\n\n  "},
		From:  DataFormatJSON,
		To:    DataFormatYAML,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if !strings.Contains(result.Output, "a:") {
		t.Errorf("输出 %q 缺少内容", result.Output)
	}
}

// TestFormatConvertYAMLHexToJSON 覆盖「YAML 数字字面量直接写入 JSON 导致非法输出」。
func TestFormatConvertYAMLHexToJSON(t *testing.T) {
	result, err := FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: "value: 0x10\n"},
		From:  DataFormatYAML,
		To:    DataFormatJSON,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if !strings.Contains(result.Output, "16") {
		t.Errorf("输出 %q 未把 0x10 转成 16", result.Output)
	}
	if strings.Contains(result.Output, "0x10") {
		t.Errorf("输出 %q 含非法的 JSON 数字", result.Output)
	}
}

// TestFormatConvertYAMLOctalToJSON 覆盖八进制。
func TestFormatConvertYAMLOctalToJSON(t *testing.T) {
	result, err := FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: "value: 0o17\n"},
		From:  DataFormatYAML,
		To:    DataFormatJSON,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if !strings.Contains(result.Output, "15") {
		t.Errorf("输出 %q 未把 0o17 转成 15", result.Output)
	}
}

// TestFormatConvertYAMLNonFiniteRejected 覆盖「非有限数字有明确策略」。
func TestFormatConvertYAMLNonFiniteRejected(t *testing.T) {
	_, err := FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: "value: .inf\n"},
		From:  DataFormatYAML,
		To:    DataFormatJSON,
	})
	if err == nil {
		t.Fatal("非有限数应被明确拒绝")
	}
}

// TestFormatConvertRejectsInvalidXMLKey 覆盖「格式转换生成 XML 时把任意
// JSON 键直接作为元素名」。
func TestFormatConvertRejectsInvalidXMLKey(t *testing.T) {
	for _, key := range []string{"1", "a b", "<x>"} {
		_, err := FormatConvert(&FormatConvertRequest{
			Input: TextInput{Data: `{"` + key + `":1}`},
			From:  DataFormatJSON,
			To:    DataFormatXML,
		})
		if err == nil {
			t.Errorf("键 %q 应被拒绝", key)
		}
	}
}

// TestFormatConvertValidXMLKeyAccepted 覆盖合法键仍能生成 XML。
func TestFormatConvertValidXMLKeyAccepted(t *testing.T) {
	result, err := FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: `{"a-b":{"c.d":1}}`},
		From:  DataFormatJSON,
		To:    DataFormatXML,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if !strings.Contains(result.Output, "<a-b>") {
		t.Errorf("输出 %q 缺少元素", result.Output)
	}
}

// TestFormatConvertXMLWithAttributesIsLossy 覆盖「格式转换丢失 XML 属性等
// 信息却始终标记无损」。
func TestFormatConvertXMLWithAttributesIsLossy(t *testing.T) {
	result, err := FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: `<root id="1"><child>text</child></root>`},
		From:  DataFormatXML,
		To:    DataFormatJSON,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if !result.Lossy {
		t.Error("含属性的 XML 转换应标记为有损")
	}
	if result.LossyReason == "" {
		t.Error("有损时必须说明原因")
	}
}

// TestFormatConvertPlainXMLIsLossless 覆盖无属性、无混合内容时仍然无损。
func TestFormatConvertPlainXMLIsLossless(t *testing.T) {
	result, err := FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: `<root><child>text</child></root>`},
		From:  DataFormatXML,
		To:    DataFormatJSON,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if result.Lossy {
		t.Errorf("普通 XML 转换不应标记为有损：%s", result.LossyReason)
	}
}
