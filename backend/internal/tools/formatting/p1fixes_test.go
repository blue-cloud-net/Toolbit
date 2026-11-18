package formatting

import (
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestFormatConvertYAMLAliasCycle 覆盖「YAML 自引用别名造成无限递归」：
// 自引用别名必须被**拒绝**，而不是栈溢出。
func TestFormatConvertYAMLAliasCycle(t *testing.T) {
	_, err := FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: "a: &a [*a]"},
		From:  DataFormatYAML,
		To:    DataFormatJSON,
	})
	assertCode(t, err, toolerr.CodeInvalidYAML)
}

// TestFormatConvertYAMLAliasExpansion 覆盖「无环别名也能放大输出」：
// 指数展开必须受节点预算限制。
func TestFormatConvertYAMLAliasExpansion(t *testing.T) {
	// 经典的 billion laughs：每一层把上一层引用四次。
	const bomb = `a: &a ["x","x","x","x"]
b: &b [*a,*a,*a,*a]
c: &c [*b,*b,*b,*b]
d: &d [*c,*c,*c,*c]
e: &e [*d,*d,*d,*d]
f: &f [*e,*e,*e,*e]
g: &g [*f,*f,*f,*f]
h: &h [*g,*g,*g,*g]
`
	_, err := FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: bomb},
		From:  DataFormatYAML,
		To:    DataFormatJSON,
	})
	assertCode(t, err, toolerr.CodeInvalidYAML)
}

// TestFormatConvertYAMLNormalAlias 覆盖「普通锚点正常转换」。
func TestFormatConvertYAMLNormalAlias(t *testing.T) {
	result, err := FormatConvert(&FormatConvertRequest{
		Input: TextInput{Data: "base: &base\n  name: toolbit\ncopy: *base\n"},
		From:  DataFormatYAML,
		To:    DataFormatJSON,
	})
	if err != nil {
		t.Fatalf("YAML 转换失败：%v", err)
	}
	if !strings.Contains(result.Output, "toolbit") {
		t.Errorf("输出 %q 缺少别名指向的内容", result.Output)
	}
}

// TestHTMLFormatKeepsScriptContent 覆盖「HTML 格式化改写脚本内容」：
// script / style 的内容必须原样保留。
func TestHTMLFormatKeepsScriptContent(t *testing.T) {
	const script = `<script>if(a < b)x && y;</script>`
	result, err := HTMLFormat(&HTMLFormatRequest{
		Input: TextInput{Data: script},
	})
	if err != nil {
		t.Fatalf("格式化失败：%v", err)
	}
	if !strings.Contains(result.Output, "if(a < b)x && y;") {
		t.Errorf("输出 %q 改写了脚本内容", result.Output)
	}
	if strings.Contains(result.Output, "&lt;") || strings.Contains(result.Output, "&amp;") {
		t.Errorf("输出 %q 转义了脚本内容", result.Output)
	}

	const style = `<style>.a{color:red}</style>`
	styled, err := HTMLFormat(&HTMLFormatRequest{
		Input: TextInput{Data: style},
	})
	if err != nil {
		t.Fatalf("格式化失败：%v", err)
	}
	if !strings.Contains(styled.Output, ".a{color:red}") {
		t.Errorf("输出 %q 改写了样式内容", styled.Output)
	}
}

// TestHTMLFormatKeepsPreWhitespace 覆盖「pre/textarea 边界空白被删除」。
func TestHTMLFormatKeepsPreWhitespace(t *testing.T) {
	const pre = "<pre>  keep\n  this  </pre>"
	result, err := HTMLFormat(&HTMLFormatRequest{
		Input: TextInput{Data: pre},
	})
	if err != nil {
		t.Fatalf("格式化失败：%v", err)
	}
	if !strings.Contains(result.Output, "<pre>  keep\n  this  </pre>") {
		t.Errorf("输出 %q 丢失了 pre 的空白", result.Output)
	}

	const textarea = "<textarea>  raw  </textarea>"
	ta, err := HTMLFormat(&HTMLFormatRequest{
		Input: TextInput{Data: textarea},
	})
	if err != nil {
		t.Fatalf("格式化失败：%v", err)
	}
	if !strings.Contains(ta.Output, "<textarea>  raw  </textarea>") {
		t.Errorf("输出 %q 丢失了 textarea 的空白", ta.Output)
	}
}

// TestHTMLFormatKeepsInlineSpace 覆盖「内联元素间空格丢失」。
func TestHTMLFormatKeepsInlineSpace(t *testing.T) {
	minified, err := HTMLFormat(&HTMLFormatRequest{
		Input:  TextInput{Data: `<span>a</span> <span>b</span>`},
		Action: ActionMinify,
	})
	if err != nil {
		t.Fatalf("压缩失败：%v", err)
	}
	if minified.Output != `<span>a</span> <span>b</span>` {
		t.Errorf("压缩输出 %q 丢失了内联元素之间的空格", minified.Output)
	}
}

// TestHTMLFormatMinifyKeepsScriptContent 覆盖「压缩改写脚本内容」。
func TestHTMLFormatMinifyKeepsScriptContent(t *testing.T) {
	result, err := HTMLFormat(&HTMLFormatRequest{
		Input:  TextInput{Data: `<script>if(a < b)x && y;</script>`},
		Action: ActionMinify,
	})
	if err != nil {
		t.Fatalf("压缩失败：%v", err)
	}
	if result.Output != `<script>if(a < b)x && y;</script>` {
		t.Errorf("压缩输出 %q 改写了脚本内容", result.Output)
	}
}

// TestJSFormatKeepsTemplateContent 覆盖「JavaScript 缩进重映射会修改
// 多行模板字符串内容」：模板字符串的行首空白必须原样保留。
func TestJSFormatKeepsTemplateContent(t *testing.T) {
	const src = "const a = `line1\n    line2\n        line3`;\n"

	for _, indent := range []int{2, 4, 8} {
		result, err := JSFormat(&JSFormatRequest{
			Input:  TextInput{Data: src},
			Indent: indent,
		})
		if err != nil {
			t.Fatalf("格式化失败：%v", err)
		}
		out := result.Output
		if !strings.Contains(out, "\n    line2\n") {
			t.Errorf("缩进 %d 的输出 %q 改写了模板字符串内容", indent, out)
		}
		if !strings.Contains(out, "\n        line3`;") {
			t.Errorf("缩进 %d 的输出 %q 改写了模板字符串内容", indent, out)
		}
	}
}

// TestJSFormatKeepsTemplateQuotes 覆盖模板字符串里的引号不被改写。
func TestJSFormatKeepsTemplateQuotes(t *testing.T) {
	const src = "const a = `say \"hi\"`;\n"
	result, err := JSFormat(&JSFormatRequest{
		Input:  TextInput{Data: src},
		Quotes: JSQuotesSingle,
	})
	if err != nil {
		t.Fatalf("格式化失败：%v", err)
	}
	if !strings.Contains(result.Output, `say "hi"`) {
		t.Errorf("输出 %q 改写了模板字符串里的引号", result.Output)
	}
}

// TestJSFormatKeepsTemplateSemicolon 覆盖模板字符串里的分号不被删掉。
func TestJSFormatKeepsTemplateSemicolon(t *testing.T) {
	const src = "const a = `end;`;\n"
	semi := false
	result, err := JSFormat(&JSFormatRequest{
		Input: TextInput{Data: src},
		Semi:  &semi,
	})
	if err != nil {
		t.Fatalf("格式化失败：%v", err)
	}
	if !strings.Contains(result.Output, "`end;`") {
		t.Errorf("输出 %q 删掉了模板字符串里的分号", result.Output)
	}
}

// TestHTMLFormatPreservesMixedWhitespace 覆盖空白敏感子树与混合文本。
func TestHTMLFormatPreservesMixedWhitespace(t *testing.T) {
	for _, action := range []string{ActionFormat, ActionMinify} {
		for _, input := range []string{
			"<div><pre>  a<b>b</b>  c\n</pre></div>",
			"<pre><code>  </code></pre>",
			"<div><p>Hello <span>world</span> !</p></div>",
			"<div><p>a<span>b</span>c</p></div>",
			"<div><textarea>\n\nhello</textarea></div>",
		} {
			result, err := HTMLFormat(&HTMLFormatRequest{Input: TextInput{Data: input}, Action: action})
			if err != nil {
				t.Fatal(err)
			}
			// 比较解析后的文本，忽略格式化允许插入的块间空白。
			for _, tag := range []string{"pre", "p", "textarea"} {
				before := htmlElementText(t, input, tag)
				after := htmlElementText(t, result.Output, tag)
				if before != after {
					t.Errorf("%s %s: text changed: %q -> %q; output %q", action, tag, before, after, result.Output)
				}
			}
		}
	}
}

func htmlElementText(t *testing.T, input, tag string) string {
	t.Helper()
	node, err := html.Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	var text func(*html.Node) string
	text = func(n *html.Node) string {
		if n.Type == html.TextNode {
			return n.Data
		}
		var out string
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			out += text(c)
		}
		return out
	}
	var find func(*html.Node) string
	find = func(n *html.Node) string {
		if n.Type == html.ElementNode && n.Data == tag {
			return text(n)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if result := find(c); result != "" {
				return result
			}
		}
		return ""
	}
	return find(node)
}

// TestJSFormatKeepsEscapedNewline 覆盖模板中的续行不应导致后续行号错位。
func TestJSFormatKeepsEscapedNewline(t *testing.T) {
	input := "const value = `first\\\n    second\n        third`;"
	result, err := JSFormat(&JSFormatRequest{Input: TextInput{Data: input}, Indent: 2})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.Output, "`first\\\n    second\n        third`") {
		t.Fatalf("模板续行被改写：%q", result.Output)
	}
}
