package formatting

import (
	"strings"
	"testing"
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
