package formatting

import (
	"strings"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestXMLFormatExtractKeepsCDATA 覆盖「提取文本」保留 CDATA：
//
// CDATA 是内容的一部分，必须原样进入文本。
func TestXMLFormatExtractKeepsCDATA(t *testing.T) {
	const input = `<root><note><![CDATA[raw < text & more]]></note></root>`

	result, err := XMLFormat(&XMLFormatRequest{
		Input:  TextInput{Data: input},
		Action: actionExtractXML,
	})
	if err != nil {
		t.Fatalf("提取失败：%v", err)
	}
	if !result.Valid {
		t.Fatal("提取应当合法")
	}
	if !strings.Contains(result.Text, "raw < text & more") {
		t.Errorf("文本 %q 丢了 CDATA 内容", result.Text)
	}
}

// TestXMLFormatExtractCountsInstructionsAndComments 覆盖处理指令与注释的丢弃计数：
//
// 处理指令（含 XML 声明）与注释都不进文本，只计数。
func TestXMLFormatExtractCountsInstructionsAndComments(t *testing.T) {
	const input = `<?xml version="1.0" encoding="UTF-8"?>
<!-- 顶部注释 -->
<root><?target instruction?><a>正文</a><!-- 内部注释 --></root>`

	result, err := XMLFormat(&XMLFormatRequest{
		Input:  TextInput{Data: input},
		Action: actionExtractXML,
	})
	if err != nil {
		t.Fatalf("提取失败：%v", err)
	}
	if result.SkippedProcessingInstructions != 2 {
		t.Errorf("跳过处理指令 = %d，期望 2", result.SkippedProcessingInstructions)
	}
	if result.SkippedComments != 2 {
		t.Errorf("跳过注释 = %d，期望 2", result.SkippedComments)
	}
	if strings.Contains(result.Text, "注释") || strings.Contains(result.Text, "instruction") {
		t.Errorf("文本 %q 混入了注释或处理指令", result.Text)
	}
	if !strings.Contains(result.Text, "正文") {
		t.Errorf("文本 %q 丢了正文", result.Text)
	}
}

// TestXMLFormatExtractIncludeAttributes 覆盖属性附加选项：
//
// 缺省只输出文本；打开后属性以 ` {name="value"}` 的固定格式附在文本后。
func TestXMLFormatExtractIncludeAttributes(t *testing.T) {
	const input = `<catalog><book id="1" lang="zh"><title>标题</title></book></catalog>`

	without, err := XMLFormat(&XMLFormatRequest{
		Input:  TextInput{Data: input},
		Action: actionExtractXML,
	})
	if err != nil {
		t.Fatalf("提取失败：%v", err)
	}
	if strings.Contains(without.Text, "id=") {
		t.Errorf("缺省不应带属性，文本 %q", without.Text)
	}
	if !strings.Contains(without.Text, "标题") {
		t.Errorf("文本 %q 丢了正文", without.Text)
	}

	with, err := XMLFormat(&XMLFormatRequest{
		Input:             TextInput{Data: input},
		Action:            actionExtractXML,
		IncludeAttributes: true,
	})
	if err != nil {
		t.Fatalf("提取失败：%v", err)
	}
	if !strings.Contains(with.Text, `{id="1", lang="zh"}`) {
		t.Errorf("文本 %q 缺少属性", with.Text)
	}
}

// TestXMLFormatExtractDecodesEntities 覆盖「提取文本」解码实体。
func TestXMLFormatExtractDecodesEntities(t *testing.T) {
	result, err := XMLFormat(&XMLFormatRequest{
		Input:  TextInput{Data: `<root>Tom &amp; Jerry &lt;3</root>`},
		Action: actionExtractXML,
	})
	if err != nil {
		t.Fatalf("提取失败：%v", err)
	}
	if !strings.Contains(result.Text, "Tom & Jerry") {
		t.Errorf("文本 %q 未解码 &amp;", result.Text)
	}
}

// TestXMLFormatExtractRejectsDoctype 覆盖 DOCTYPE 维持拒绝：
//
// DOCTYPE 是 XXE 的入口，提取动作直接拒绝这类文档，
// 而不是把声明悄悄丢掉。
func TestXMLFormatExtractRejectsDoctype(t *testing.T) {
	const input = `<!DOCTYPE root SYSTEM "root.dtd"><root><a>正文</a></root>`

	result, err := XMLFormat(&XMLFormatRequest{
		Input:  TextInput{Data: input},
		Action: actionExtractXML,
	})
	if err != nil {
		t.Fatalf("提取失败：%v", err)
	}
	if result.Valid {
		t.Error("带 DOCTYPE 的文档应当被拒绝")
	}
	if result.Error == nil {
		t.Fatal("应当给出错误原因")
	}
	if result.Error.Message != "DOCTYPE is not supported" {
		t.Errorf("错误原因 = %q，期望 DOCTYPE is not supported", result.Error.Message)
	}
	if result.Text != "" {
		t.Errorf("被拒绝时不应输出文本，实际 %q", result.Text)
	}
}

// TestXMLFormatExtractRejectsUnknownAction 覆盖非法动作名。
func TestXMLFormatExtractRejectsUnknownAction(t *testing.T) {
	_, err := XMLFormat(&XMLFormatRequest{
		Input:  TextInput{Data: `<root>x</root>`},
		Action: "extract ",
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestXMLFormatExtractKeepsOtherActions 覆盖既有动作不受影响：
//
// 加了 extract 之后 format / minify / validate 仍然照旧。
func TestXMLFormatExtractKeepsOtherActions(t *testing.T) {
	const input = `<?xml version="1.0"?><root><!-- c --><a>1</a></root>`

	formatted, err := XMLFormat(&XMLFormatRequest{
		Input:  TextInput{Data: input},
		Action: ActionFormat,
	})
	if err != nil {
		t.Fatalf("格式化失败：%v", err)
	}
	if !strings.Contains(formatted.Output, "<a>1</a>") {
		t.Errorf("格式化输出 = %q，丢了正文", formatted.Output)
	}

	validated, err := XMLFormat(&XMLFormatRequest{
		Input:  TextInput{Data: input},
		Action: ActionValidate,
	})
	if err != nil {
		t.Fatalf("校验失败：%v", err)
	}
	if !validated.Valid {
		t.Error("合法文档应当校验通过")
	}
}
