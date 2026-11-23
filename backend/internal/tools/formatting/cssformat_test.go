package formatting

import (
	"strings"
	"testing"
)

func TestCSSFormatFormats(t *testing.T) {
	req := &CSSFormatRequest{
		Input:  TextInput{Data: "a{color:red;margin:0 auto}"},
		Action: ActionFormat,
		Indent: 2,
	}
	res, err := CSSFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Valid {
		t.Fatalf("expected valid, got error %+v", res.Error)
	}
	want := "a {\n  color: red;\n  margin: 0 auto;\n}"
	if res.Output != want {
		t.Fatalf("got:\n%q\nwant:\n%q", res.Output, want)
	}
}

func TestCSSFormatNestedAtRule(t *testing.T) {
	src := "@media screen{a{color:red}}"
	req := &CSSFormatRequest{
		Input:  TextInput{Data: src},
		Action: ActionFormat,
		Indent: 2,
	}
	res, err := CSSFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "@media screen {\n  a {\n    color: red;\n  }\n}"
	if res.Output != want {
		t.Fatalf("got:\n%q\nwant:\n%q", res.Output, want)
	}
}

func TestCSSFormatKeepsCustomPropertyWhitespace(t *testing.T) {
	// 自定义属性的值是任意记号序列，内部空白可能有意义，必须逐字保留。
	src := "a{--custom: 1px  solid blue;}"
	req := &CSSFormatRequest{
		Input:  TextInput{Data: src},
		Action: ActionFormat,
	}
	res, err := CSSFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(res.Output, "--custom: 1px  solid blue;") {
		t.Fatalf("custom property whitespace not preserved: %q", res.Output)
	}
}

func TestCSSFormatKeepsValueVerbatim(t *testing.T) {
	// 值里的函数与字符串不得被改写。
	src := `a{transform:translate(1px, 2px);content:"x, y"}`
	req := &CSSFormatRequest{
		Input:  TextInput{Data: src},
		Action: ActionFormat,
	}
	res, err := CSSFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(res.Output, `translate(1px, 2px)`) {
		t.Fatalf("function call not preserved: %q", res.Output)
	}
	if !strings.Contains(res.Output, `content: "x, y";`) {
		t.Fatalf("string value not preserved: %q", res.Output)
	}
}

func TestCSSFormatKeepsCalcSpacing(t *testing.T) {
	// calc() 的运算符两侧空格**必需**，不能被规范化掉。
	src := `a{width:calc(1px + 2px)}`
	req := &CSSFormatRequest{
		Input:  TextInput{Data: src},
		Action: ActionFormat,
	}
	res, err := CSSFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(res.Output, "calc(1px + 2px)") {
		t.Fatalf("calc spacing not preserved: %q", res.Output)
	}
}

func TestCSSFormatSelectorSpacing(t *testing.T) {
	src := `.a,.b>.c:hover{d:red}`
	req := &CSSFormatRequest{
		Input:  TextInput{Data: src},
		Action: ActionFormat,
	}
	res, err := CSSFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(res.Output, ".a, .b > .c:hover") {
		t.Fatalf("selector not reformatted: %q", res.Output)
	}
}

func TestCSSFormatAttributeSelectorSpacing(t *testing.T) {
	src := `#id[data-x="y"]{d:red}`
	req := &CSSFormatRequest{
		Input:  TextInput{Data: src},
		Action: ActionFormat,
	}
	res, err := CSSFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(res.Output, `#id[data-x="y"]`) {
		t.Fatalf("attribute selector not preserved: %q", res.Output)
	}
}

func TestCSSFormatDropsCommentsWhenAsked(t *testing.T) {
	no := false
	src := "/* c */ a{color:red}"
	req := &CSSFormatRequest{
		Input:        TextInput{Data: src},
		Action:       ActionFormat,
		KeepComments: &no,
	}
	res, err := CSSFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(res.Output, "/* c */") {
		t.Fatalf("comment should be dropped: %q", res.Output)
	}
	if !res.CommentsLost {
		t.Fatal("expected commentsLost to be reported")
	}
}

func TestCSSFormatKeepsCommentsByDefault(t *testing.T) {
	src := "/* c */ a{color:red}"
	req := &CSSFormatRequest{
		Input:  TextInput{Data: src},
		Action: ActionFormat,
	}
	res, err := CSSFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(res.Output, "/* c */") {
		t.Fatalf("comment should be kept: %q", res.Output)
	}
	if res.CommentsLost {
		t.Fatal("commentsLost should be false")
	}
}

func TestCSSFormatMinify(t *testing.T) {
	req := &CSSFormatRequest{
		Input:  TextInput{Data: "a {\n  color: red;\n}\n"},
		Action: ActionMinify,
	}
	res, err := CSSFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Valid {
		t.Fatalf("expected valid, got %+v", res.Error)
	}
	if !strings.Contains(res.Output, "a{color:red}") {
		t.Fatalf("unexpected minified output: %q", res.Output)
	}
}

func TestCSSFormatValidate(t *testing.T) {
	req := &CSSFormatRequest{
		Input:  TextInput{Data: "a{color:red}"},
		Action: ActionValidate,
	}
	res, err := CSSFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Valid {
		t.Fatalf("expected valid, got %+v", res.Error)
	}
	if res.Output != "" {
		t.Fatalf("validate must not return output, got %q", res.Output)
	}
}

func TestCSSFormatSyntaxErrorHasPosition(t *testing.T) {
	req := &CSSFormatRequest{
		Input:  TextInput{Data: "a{color:red}\nb{color:blue"},
		Action: ActionFormat,
	}
	res, err := CSSFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Valid {
		t.Fatal("expected invalid")
	}
	if res.Error == nil {
		t.Fatal("expected error detail")
	}
	if res.Error.Line == 0 {
		t.Fatalf("expected error line, got %+v", res.Error)
	}
}

func TestCSSFormatRejectsUnknownAction(t *testing.T) {
	req := &CSSFormatRequest{
		Input:  TextInput{Data: "a{}"},
		Action: "beautify",
	}
	if _, err := CSSFormat(req); err == nil {
		t.Fatal("expected field validation error")
	}
}

func TestCSSFormatRejectsEmptyInput(t *testing.T) {
	req := &CSSFormatRequest{
		Input:  TextInput{},
		Action: ActionFormat,
	}
	if _, err := CSSFormat(req); err == nil {
		t.Fatal("expected missing field error")
	}
}
