package formatting

import (
	"strings"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestFormatConvertReportsXMLAttributeLoss 覆盖「XML 属性丢失要逐条报出
// 位置与种类」，而不只是一个 lossy 布尔。
func TestFormatConvertReportsXMLAttributeLoss(t *testing.T) {
	result, err := FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: `<book id="1"><title>go</title></book>`},
		From:  DataFormatXML,
		To:    DataFormatJSON,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if !result.Lossy {
		t.Fatal("含属性的 XML 转换应标记为有损")
	}
	if result.LossyReason != FormatLossXMLAttributes {
		t.Errorf("lossyReason = %q，期望 %q", result.LossyReason, FormatLossXMLAttributes)
	}
	if len(result.Losses) != 1 {
		t.Fatalf("丢失条数 = %d，期望 1", len(result.Losses))
	}
	loss := result.Losses[0]
	if loss.Kind != FormatLossXMLAttributes {
		t.Errorf("kind = %q，期望 %q", loss.Kind, FormatLossXMLAttributes)
	}
	if loss.Path != "book" {
		t.Errorf("path = %q，期望 %q", loss.Path, "book")
	}
	if loss.Detail != FormatLossDetailAttributesDropped {
		t.Errorf("detail = %q，期望 %q", loss.Detail, FormatLossDetailAttributesDropped)
	}
}

// TestFormatConvertReportsMixedContentLoss 覆盖「混合内容（文本与子元素并存）
// 的丢失单独成条」。
func TestFormatConvertReportsMixedContentLoss(t *testing.T) {
	result, err := FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: `<p>text<b>bold</b></p>`},
		From:  DataFormatXML,
		To:    DataFormatJSON,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if len(result.Losses) != 1 {
		t.Fatalf("丢失条数 = %d，期望 1", len(result.Losses))
	}
	if result.Losses[0].Kind != FormatLossMixedContent {
		t.Errorf("kind = %q，期望 %q", result.Losses[0].Kind, FormatLossMixedContent)
	}
	if result.Losses[0].Path != "p" {
		t.Errorf("path = %q，期望 %q", result.Losses[0].Path, "p")
	}
}

// TestFormatConvertReportsNullDroppedForTOML 覆盖「空值在 TOML 里没有表示：
// 键被丢弃并报出 nullDropped」。
//
// 回归背景：go-toml 拒绝编码 nil 接口，此前含 null 的 JSON 转 TOML
// 会直接以内部错误结束，用户拿不到任何可用的转换结果。
func TestFormatConvertReportsNullDroppedForTOML(t *testing.T) {
	result, warnings, err := FormatConvertWithWarnings(&FormatConvertRequest{
		Input: TextInput{Data: `{"a":1,"b":null}`},
		From:  DataFormatJSON,
		To:    DataFormatTOML,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if !result.Lossy {
		t.Fatal("丢弃空值应标记为有损")
	}
	if len(result.Losses) != 1 {
		t.Fatalf("丢失条数 = %d，期望 1", len(result.Losses))
	}
	if result.Losses[0].Kind != FormatLossNullDropped {
		t.Errorf("kind = %q，期望 %q", result.Losses[0].Kind, FormatLossNullDropped)
	}
	if result.Losses[0].Path != "b" {
		t.Errorf("path = %q，期望 %q", result.Losses[0].Path, "b")
	}
	if strings.Contains(result.Output, "b") {
		t.Errorf("输出不应保留被丢弃的键：%s", result.Output)
	}
	if len(warnings) != 1 || warnings[0].Code != toolerr.WarnLossyFormat {
		t.Errorf("应有 LOSSY_FORMAT 警告，实际 %v", warnings)
	}
}

// TestFormatConvertReportsNullDroppedForXML 覆盖「空值在 XML 里渲染成空元素，
// 属于有损」。
func TestFormatConvertReportsNullDroppedForXML(t *testing.T) {
	result, err := FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: `{"a":null}`},
		From:  DataFormatJSON,
		To:    DataFormatXML,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if len(result.Losses) != 1 {
		t.Fatalf("丢失条数 = %d，期望 1", len(result.Losses))
	}
	if result.Losses[0].Kind != FormatLossNullDropped {
		t.Errorf("kind = %q，期望 %q", result.Losses[0].Kind, FormatLossNullDropped)
	}
}

// TestFormatConvertLosslessHasNoLosses 覆盖「无损转换的 losses 为空」。
func TestFormatConvertLosslessHasNoLosses(t *testing.T) {
	result, err := FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: `{"a":1}`},
		From:  DataFormatJSON,
		To:    DataFormatYAML,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if result.Lossy {
		t.Error("无损转换不应标记为有损")
	}
	if len(result.Losses) != 0 {
		t.Errorf("丢失条数 = %d，期望 0", len(result.Losses))
	}
}

// TestFormatConvertRejectsEmptyXMLRoot 覆盖「XML 空根改走 INVALID_FIELD」。
//
// 回归背景：此前空根被当成 null 值继续转换，用户看不出输入根本不是文档。
func TestFormatConvertRejectsEmptyXMLRoot(t *testing.T) {
	_, err := FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: `<!-- 只有注释 -->`},
		From:  DataFormatXML,
		To:    DataFormatJSON,
	})
	if err == nil {
		t.Fatal("空根 XML 应报错")
	}
	toolErr, ok := err.(*toolerr.Error)
	if !ok {
		t.Fatalf("期望 *toolerr.Error，实际 %T", err)
	}
	if toolErr.Code != toolerr.CodeInvalidField {
		t.Errorf("错误码 = %s，期望 %s", toolErr.Code, toolerr.CodeInvalidField)
	}
	if toolErr.Params["field"] != "input" {
		t.Errorf("field = %v，期望 input", toolErr.Params["field"])
	}
}

// TestFormatConvertRejectsXMLRootWithoutMember 覆盖「渲染 XML 时空对象
// 也走 INVALID_FIELD」，不再是裸 fmt.Errorf。
func TestFormatConvertRejectsXMLRootWithoutMember(t *testing.T) {
	_, err := FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: `{}`},
		From:  DataFormatJSON,
		To:    DataFormatXML,
	})
	if err == nil {
		t.Fatal("空对象转 XML 应报错")
	}
	toolErr, ok := err.(*toolerr.Error)
	if !ok {
		t.Fatalf("期望 *toolerr.Error，实际 %T", err)
	}
	if toolErr.Code != toolerr.CodeInvalidField {
		t.Errorf("错误码 = %s，期望 %s", toolErr.Code, toolerr.CodeInvalidField)
	}
}

// TestFormatConvertInvalidXMLNameDoesNotEchoInput 覆盖「非法元素名不回显
// 用户输入」。
func TestFormatConvertInvalidXMLNameDoesNotEchoInput(t *testing.T) {
	_, err := FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: `{"not a name":"x"}`},
		From:  DataFormatJSON,
		To:    DataFormatXML,
	})
	if err == nil {
		t.Fatal("非法元素名应报错")
	}
	toolErr, ok := err.(*toolerr.Error)
	if !ok {
		t.Fatalf("期望 *toolerr.Error，实际 %T", err)
	}
	if toolErr.Code != toolerr.CodeInvalidField {
		t.Errorf("错误码 = %s，期望 %s", toolErr.Code, toolerr.CodeInvalidField)
	}
	if actual, _ := toolErr.Params["actual"].(string); strings.Contains(actual, "not a name") {
		t.Errorf("错误参数回显了用户输入：%s", actual)
	}
}
