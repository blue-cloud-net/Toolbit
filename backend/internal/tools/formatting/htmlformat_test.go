package formatting

import (
	"strings"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestHTMLFormatRemoveComments 覆盖「移除注释」选项：
// 打开后普通注释被删掉，关闭时（缺省）注释仍在。
func TestHTMLFormatRemoveComments(t *testing.T) {
	const input = `<div><!-- 注释 --><p>hello</p></div>`

	kept, err := HTMLFormat(&HTMLFormatRequest{Input: TextInput{Data: input}})
	if err != nil {
		t.Fatalf("格式化失败：%v", err)
	}
	if !strings.Contains(kept.Output, "<!--注释-->") {
		t.Errorf("缺省应保留注释，输出 %q", kept.Output)
	}

	removed, err := HTMLFormat(&HTMLFormatRequest{
		Input:          TextInput{Data: input},
		RemoveComments: true,
	})
	if err != nil {
		t.Fatalf("格式化失败：%v", err)
	}
	if strings.Contains(removed.Output, "注释") {
		t.Errorf("输出 %q 仍含注释", removed.Output)
	}
	if !strings.Contains(removed.Output, "<p>hello</p>") {
		t.Errorf("输出 %q 丢了正文内容", removed.Output)
	}
}

// TestHTMLFormatMinifyRemoveComments 覆盖压缩路径的移除注释。
func TestHTMLFormatMinifyRemoveComments(t *testing.T) {
	result, err := HTMLFormat(&HTMLFormatRequest{
		Input:          TextInput{Data: `<div><!-- 注释 --><p>hello</p></div>`},
		Action:         ActionMinify,
		RemoveComments: true,
	})
	if err != nil {
		t.Fatalf("压缩失败：%v", err)
	}
	if result.Output != `<div><p>hello</p></div>` {
		t.Errorf("压缩输出 = %q，期望 <div><p>hello</p></div>", result.Output)
	}
}

// TestHTMLFormatKeepsConditionalComments 覆盖条件注释：
// 条件注释里装的是标记，移除注释时**必须**保留。
func TestHTMLFormatKeepsConditionalComments(t *testing.T) {
	const conditional = "<!--[if IE]><p>ie</p><![endif]-->"

	for _, action := range []string{ActionFormat, ActionMinify} {
		result, err := HTMLFormat(&HTMLFormatRequest{
			Input:          TextInput{Data: conditional},
			Action:         action,
			RemoveComments: true,
		})
		if err != nil {
			t.Fatalf("%s 失败：%v", action, err)
		}
		if !strings.Contains(result.Output, "[if IE]") {
			t.Errorf("%s 输出 %q 丢了条件注释", action, result.Output)
		}
	}
}

// TestHTMLFormatRemoveCommentsKeepsWhitespace 覆盖「移除注释不改写空白语义」：
// `pre` / `textarea` / `script` / `style` 与内联元素之间的空白必须原样保留。
func TestHTMLFormatRemoveCommentsKeepsWhitespace(t *testing.T) {
	for _, action := range []string{ActionFormat, ActionMinify} {
		for _, input := range []string{
			"<div><pre>  a<!-- c -->b  </pre></div>",
			"<div><textarea>  raw  </textarea></div>",
			"<div><script>if(a < b)x;</script></div>",
			"<div><style>.a{color:red}</style></div>",
			"<div><span>a</span> <span>b</span></div>",
		} {
			result, err := HTMLFormat(&HTMLFormatRequest{
				Input:          TextInput{Data: input},
				Action:         action,
				RemoveComments: true,
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, tag := range []string{"pre", "textarea", "script", "style", "span"} {
				before := htmlElementText(t, input, tag)
				after := htmlElementText(t, result.Output, tag)
				if before != after {
					t.Errorf("%s %s: text changed: %q -> %q; output %q",
						action, tag, before, after, result.Output)
				}
			}
		}
	}
}

// TestHTMLFormatRemoveCommentsKeepsDoctype 覆盖移除注释时 DOCTYPE 不受影响。
//
// 片段解析（`html.ParseFragment`）在 body 上下文里**忽略** DOCTYPE 记号，
// 因此 DOCTYPE 本来就不在输出里；这条用例只是确认移除注释没有额外副作用。
func TestHTMLFormatRemoveCommentsKeepsDoctype(t *testing.T) {
	result, err := HTMLFormat(&HTMLFormatRequest{
		Input:          TextInput{Data: `<!DOCTYPE html><!-- 注释 --><p>x</p>`},
		Action:         ActionMinify,
		RemoveComments: true,
	})
	if err != nil {
		t.Fatalf("压缩失败：%v", err)
	}
	if result.Output != "<p>x</p>" {
		t.Errorf("压缩输出 = %q，期望 <p>x</p>", result.Output)
	}
}

// TestHTMLFormatExtractSkipsScriptStyle 覆盖「提取文本」跳过脚本与样式：
//
// script / style 的内容**不进入**结果文本，只计数；
// 它们的文本本来就不是给人读的。
func TestHTMLFormatExtractSkipsScriptStyle(t *testing.T) {
	const input = `<div><script>var secret = 1;</script><style>.a{color:red}</style><p>正文</p></div>`

	result, err := HTMLFormat(&HTMLFormatRequest{
		Input:  TextInput{Data: input},
		Action: actionExtractHTML,
	})
	if err != nil {
		t.Fatalf("提取失败：%v", err)
	}
	if !result.Valid {
		t.Fatal("提取应当合法")
	}
	if strings.Contains(result.Text, "secret") || strings.Contains(result.Text, "color:red") {
		t.Errorf("文本 %q 混入了脚本或样式内容", result.Text)
	}
	if !strings.Contains(result.Text, "正文") {
		t.Errorf("文本 %q 丢了正文", result.Text)
	}
	if result.SkippedScriptBlocks != 1 {
		t.Errorf("跳过脚本块 = %d，期望 1", result.SkippedScriptBlocks)
	}
	if result.SkippedStyleBlocks != 1 {
		t.Errorf("跳过样式块 = %d，期望 1", result.SkippedStyleBlocks)
	}
	if result.SkippedComments != 0 {
		t.Errorf("跳过注释 = %d，期望 0", result.SkippedComments)
	}
}

// TestHTMLFormatExtractCountsComments 覆盖「提取文本」跳过并统计注释。
func TestHTMLFormatExtractCountsComments(t *testing.T) {
	const input = `<div><!-- 一 --><p>正文</p><!-- 二 --><!-- 三 --></div>`

	result, err := HTMLFormat(&HTMLFormatRequest{
		Input:  TextInput{Data: input},
		Action: actionExtractHTML,
	})
	if err != nil {
		t.Fatalf("提取失败：%v", err)
	}
	if result.SkippedComments != 3 {
		t.Errorf("跳过注释 = %d，期望 3", result.SkippedComments)
	}
	if strings.Contains(result.Text, "注释") || strings.Contains(result.Text, "一") {
		t.Errorf("文本 %q 混入了注释", result.Text)
	}
}

// TestHTMLFormatExtractDecodesEntities 覆盖「提取文本」解码实体：
//
// 实体由解析器解码，输出的是字符本身而不是实体写法。
func TestHTMLFormatExtractDecodesEntities(t *testing.T) {
	result, err := HTMLFormat(&HTMLFormatRequest{
		Input:  TextInput{Data: `<p>Tom &amp; Jerry &lt;3 &#65;</p>`},
		Action: actionExtractHTML,
	})
	if err != nil {
		t.Fatalf("提取失败：%v", err)
	}
	if !strings.Contains(result.Text, "Tom & Jerry") {
		t.Errorf("文本 %q 未解码 &amp;", result.Text)
	}
	if strings.Contains(result.Text, "&amp;") {
		t.Errorf("文本 %q 仍留着实体写法", result.Text)
	}
}

// TestHTMLFormatExtractBlockSeparator 覆盖三种块分隔方式。
//
// 缺省是 blankLine：块之间空一行。
func TestHTMLFormatExtractBlockSeparator(t *testing.T) {
	const input = `<div><p>first</p><p>second</p></div>`

	cases := []struct {
		separator string
		want      string
	}{
		{separator: "", want: "first\n\nsecond"},
		{separator: htmlSeparatorBlankLine, want: "first\n\nsecond"},
		{separator: htmlSeparatorNewline, want: "first\nsecond"},
		{separator: htmlSeparatorSpace, want: "first second"},
	}

	for _, tc := range cases {
		result, err := HTMLFormat(&HTMLFormatRequest{
			Input:          TextInput{Data: input},
			Action:         actionExtractHTML,
			BlockSeparator: tc.separator,
		})
		if err != nil {
			t.Fatalf("分隔方式 %q 提取失败：%v", tc.separator, err)
		}
		if result.Text != tc.want {
			t.Errorf("分隔方式 %q 的文本 = %q，期望 %q", tc.separator, result.Text, tc.want)
		}
	}
}

// TestHTMLFormatExtractRejectsBlockSeparator 覆盖非法块分隔方式：
// 只能回错误码，不给「拼出来的分隔符」留歧义。
func TestHTMLFormatExtractRejectsBlockSeparator(t *testing.T) {
	_, err := HTMLFormat(&HTMLFormatRequest{
		Input:          TextInput{Data: `<p>x</p>`},
		Action:         actionExtractHTML,
		BlockSeparator: "tab",
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestHTMLFormatExtractIncludeLinks 覆盖链接附加格式：
//
// 链接文本后附地址，格式固定为 `文本 [地址]`。
func TestHTMLFormatExtractIncludeLinks(t *testing.T) {
	const input = `<p>see <a href="https://example.com">example</a> now</p>`

	without, err := HTMLFormat(&HTMLFormatRequest{
		Input:  TextInput{Data: input},
		Action: actionExtractHTML,
	})
	if err != nil {
		t.Fatalf("提取失败：%v", err)
	}
	if strings.Contains(without.Text, "example.com") {
		t.Errorf("缺省不应带地址，文本 %q", without.Text)
	}

	with, err := HTMLFormat(&HTMLFormatRequest{
		Input:        TextInput{Data: input},
		Action:       actionExtractHTML,
		IncludeLinks: true,
	})
	if err != nil {
		t.Fatalf("提取失败：%v", err)
	}
	if !strings.Contains(with.Text, "example [https://example.com]") {
		t.Errorf("文本 %q 缺少链接地址", with.Text)
	}
}

// TestHTMLFormatExtractPreservePre 覆盖 pre 的保留选项：
//
// 打开时原样保留换行与空白，关闭时压成一行。
func TestHTMLFormatExtractPreservePre(t *testing.T) {
	const input = "<div><pre>line1\n  line2</pre></div>"

	collapsed, err := HTMLFormat(&HTMLFormatRequest{
		Input:  TextInput{Data: input},
		Action: actionExtractHTML,
	})
	if err != nil {
		t.Fatalf("提取失败：%v", err)
	}
	if strings.Contains(collapsed.Text, "\n  ") {
		t.Errorf("缺省应把 pre 压成一行，文本 %q", collapsed.Text)
	}
	if !strings.Contains(collapsed.Text, "line1 line2") {
		t.Errorf("文本 %q 丢了 pre 内容", collapsed.Text)
	}

	preserved, err := HTMLFormat(&HTMLFormatRequest{
		Input:       TextInput{Data: input},
		Action:      actionExtractHTML,
		PreservePre: true,
	})
	if err != nil {
		t.Fatalf("提取失败：%v", err)
	}
	if !strings.Contains(preserved.Text, "line1\n  line2") {
		t.Errorf("文本 %q 未保留 pre 的换行与空白", preserved.Text)
	}
}

// TestHTMLFormatExtractRejectsUnknownAction 覆盖非法动作名。
func TestHTMLFormatExtractRejectsUnknownAction(t *testing.T) {
	_, err := HTMLFormat(&HTMLFormatRequest{
		Input:  TextInput{Data: `<p>x</p>`},
		Action: "extract ",
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}
