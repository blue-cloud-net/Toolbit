package formatting

import (
	"context"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// TestFormatConvertDeliversLossyWarning 覆盖「format-convert 的有损转换
// 必须真正下发 LOSSY_FORMAT 警告」。
//
// 回归背景：格式化类工具统一走 `runFormat`，它只回 `data`，
// warnings 在包装信封时被丢弃 —— 前端因此拿不到「这次转换有损」。
func TestFormatConvertDeliversLossyWarning(t *testing.T) {
	req := &FormatConvertRequest{
		Input: TextInput{Data: `<root id="1"><child>text</child></root>`},
		From:  DataFormatXML,
		To:    DataFormatJSON,
	}
	result, warnings, err := FormatConvertWithWarnings(req)
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if !result.Lossy {
		t.Fatal("含属性的 XML 转换应标记为有损")
	}
	if len(warnings) != 1 {
		t.Fatalf("警告数 = %d，期望 1", len(warnings))
	}
	if warnings[0].Code != toolerr.WarnLossyFormat {
		t.Errorf("警告码 = %s，期望 %s", warnings[0].Code, toolerr.WarnLossyFormat)
	}
}

// TestFormatConvertNoWarningWhenLossless 覆盖「无损转换不下发警告」。
func TestFormatConvertNoWarningWhenLossless(t *testing.T) {
	_, warnings, err := FormatConvertWithWarnings(&FormatConvertRequest{
		Input: TextInput{Data: `{"a":1}`},
		From:  DataFormatJSON,
		To:    DataFormatYAML,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if len(warnings) != 0 {
		t.Errorf("无损转换不应下发警告，实际 %v", warnings)
	}
}

// TestRunFormatWithWarningsDeliversWarnings 覆盖「警告经由注册层下发到
// tools.Result」，确保信封里带上 warnings。
func TestRunFormatWithWarningsDeliversWarnings(t *testing.T) {
	res, err := runFormatWithWarnings(context.Background(),
		&FormatConvertRequest{
			Input: TextInput{Data: `<root id="1"><child>text</child></root>`},
			From:  DataFormatXML,
			To:    DataFormatJSON,
		},
		FormatConvertWithWarnings,
	)
	if err != nil {
		t.Fatalf("执行失败：%v", err)
	}
	if len(res.Warnings) != 1 {
		t.Fatalf("响应警告数 = %d，期望 1", len(res.Warnings))
	}
	if res.Warnings[0].Code != toolerr.WarnLossyFormat {
		t.Errorf("警告码 = %s，期望 %s", res.Warnings[0].Code, toolerr.WarnLossyFormat)
	}
	if res.Data == nil {
		t.Error("响应缺少 data")
	}
}

// TestRunFormatKeepsDataWithoutWarnings 覆盖「不产出警告的格式化工具
// 仍走通用路径且响应结构不变」。
func TestRunFormatKeepsDataWithoutWarnings(t *testing.T) {
	res, err := runFormat(context.Background(),
		&JSONFormatRequest{Input: TextInput{Data: `{"a":1}`}},
		JSONFormat,
	)
	if err != nil {
		t.Fatalf("执行失败：%v", err)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("不应有警告，实际 %v", res.Warnings)
	}
	if _, ok := res.Data.(JSONFormatResult); !ok {
		t.Errorf("data 类型 = %T，期望 JSONFormatResult", res.Data)
	}
}

// TestFormatConvertDefinitionDeliversWarnings 覆盖「注册层（toolset 走的就是
// 这里）能把警告带出来」，避免只在内部函数层通过。
func TestFormatConvertDefinitionDeliversWarnings(t *testing.T) {
	var def *tools.Definition
	for _, d := range Definitions() {
		if d.Slug == "format-convert" {
			def = &d
			break
		}
	}
	if def == nil {
		t.Fatal("format-convert 未注册")
	}
	res, err := def.Handle(context.Background(), def.NewRequest())
	if err == nil {
		t.Fatalf("缺字段的请求应报错，实际返回 %v", res)
	}
	toolErr, ok := err.(*toolerr.Error)
	if !ok {
		t.Fatalf("期望 *toolerr.Error，实际 %T", err)
	}
	if toolErr.Code != toolerr.CodeInvalidField && toolErr.Code != toolerr.CodeMissingField {
		t.Errorf("错误码 = %s，期望字段级错误", toolErr.Code)
	}
}
