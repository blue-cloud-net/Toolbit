package formatting

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"

	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// XMLFormatRequest 是 xml-format 工具的请求。
type XMLFormatRequest struct {
	// Input 是待处理的 XML 文本。
	Input TextInput `json:"input"`
	// Action 是 format、minify、validate 或 extract。
	Action string `json:"action"`
	// Indent 是缩进宽度；默认 2。
	Indent int `json:"indent"`
	// KeepComments 是否保留注释。
	KeepComments bool `json:"keepComments"`
	// IncludeAttributes 是否把属性写进提取出的文本；缺省 false。
	IncludeAttributes bool `json:"includeAttributes"`
}

// XMLFormatResult 是 xml-format 工具的响应。
type XMLFormatResult struct {
	// Output 是处理结果；validate 时为空串。
	Output string `json:"output"`
	// Valid 是内容是否合法。
	Valid bool `json:"valid"`
	// Error 是语法错误的位置与原因；合法时为 nil。
	Error *SyntaxError `json:"error,omitempty"`
	// Text 是提取出的纯文本；extract 时有效。
	Text string `json:"text,omitempty"`
	// SkippedProcessingInstructions 是丢弃的处理指令（含 XML 声明）数量。
	SkippedProcessingInstructions int `json:"skippedProcessingInstructions,omitempty"`
	// SkippedComments 是丢弃的注释数量。
	SkippedComments int `json:"skippedComments,omitempty"`
}

// XMLFormat 美化、压缩或校验 XML。
//
// 用 `encoding/xml` 的**流式**解码器逐 token 处理：
// 这样既保住了属性顺序与原始文本内容，
// 也不会把整棵树物化成 `map[string]any` 而丢掉结构信息。
func XMLFormat(req *XMLFormatRequest) (XMLFormatResult, error) {
	if err := req.Validate(); err != nil {
		return XMLFormatResult{}, err
	}

	text, err := req.Input.Text()
	if err != nil {
		return XMLFormatResult{}, err
	}

	tokens, synErr := tokenizeXML(text)
	if synErr != nil {
		return XMLFormatResult{Output: "", Valid: false, Error: synErr}, nil
	}

	if action(req.Action) == ActionValidate {
		return XMLFormatResult{Valid: true}, nil
	}

	if action(req.Action) == actionExtractXML {
		return extractXMLFormat(text, tokens, req.IncludeAttributes), nil
	}

	var out string
	switch action(req.Action) {
	case ActionMinify:
		out = minifyXML(tokens)
	default:
		out = formatXML(tokens, indentWidth(req.Indent), req.KeepComments)
	}

	return XMLFormatResult{Output: out, Valid: true}, nil
}

// Validate 做字段级校验。
func (r *XMLFormatRequest) Validate() error {
	if err := validateXMLAction(r.Action); err != nil {
		return err
	}
	if err := validateIndent(r.Indent); err != nil {
		return err
	}
	return r.Input.Validate("input")
}

// xmlToken 是 XML 的一个词法单元。
type xmlToken struct {
	// kind 是 token 类型。
	kind xmlTokenKind
	// text 是 token 文本。
	text string
	// attrs 是属性列表（有序）。
	attrs []xmlAttr
	// procInst 标记这是处理指令（`<?…?>`）而不是 DOCTYPE 声明。
	procInst bool
}

// xmlAttr 是一个属性。
type xmlAttr struct {
	// Name 是属性名。
	Name string
	// Value 是属性值。
	Value string
}

// xmlTokenKind 是 token 类型。
type xmlTokenKind int

const (
	// xmlTokenStart 是开始标签。
	xmlTokenStart xmlTokenKind = iota
	// xmlTokenEnd 是结束标签。
	xmlTokenEnd
	// xmlTokenText 是文本内容。
	xmlTokenText
	// xmlTokenComment 是注释。
	xmlTokenComment
	// xmlTokenDirective 是处理指令或 XML 声明。
	xmlTokenDirective
)

// tokenizeXML 把 XML 文本拆成词法单元。
func tokenizeXML(text string) ([]xmlToken, *SyntaxError) {
	dec := xml.NewDecoder(strings.NewReader(text))
	dec.Strict = true

	var tokens []xmlToken

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			se := xmlSyntaxError(err)
			return nil, &se
		}

		switch t := tok.(type) {
		case xml.StartElement:
			attrs := make([]xmlAttr, 0, len(t.Attr))
			for _, a := range t.Attr {
				attrs = append(attrs, xmlAttr{
					Name:  a.Name.Local,
					Value: a.Value,
				})
			}
			tokens = append(tokens, xmlToken{
				kind:  xmlTokenStart,
				text:  t.Name.Local,
				attrs: attrs,
			})
		case xml.EndElement:
			tokens = append(tokens, xmlToken{
				kind: xmlTokenEnd,
				text: t.Name.Local,
			})
		case xml.CharData:
			content := string(t)
			if strings.TrimSpace(content) == "" {
				// 纯空白文本在缩进输出里没有意义。
				continue
			}
			tokens = append(tokens, xmlToken{
				kind: xmlTokenText,
				text: content,
			})
		case xml.Comment:
			tokens = append(tokens, xmlToken{
				kind: xmlTokenComment,
				text: string(t),
			})
		case xml.ProcInst:
			tokens = append(tokens, xmlToken{
				kind:     xmlTokenDirective,
				text:     t.Target + " " + string(t.Inst),
				procInst: true,
			})
		case xml.Directive:
			tokens = append(tokens, xmlToken{
				kind: xmlTokenDirective,
				text: string(t),
			})
		}
	}

	return tokens, nil
}

// xmlElement 是一个 XML 元素。
type xmlElement struct {
	// name 是元素名。
	name string
	// attrs 是属性列表。
	attrs []xmlAttr
	// text 是元素自身的文本内容。
	text string
	// hasText 标记是否有文本。
	hasText bool
	// children 是子元素。
	children []*xmlElement
	// comments 是元素内的注释。
	comments []string
}

// buildXMLTree 把 token 流组装成元素树。
func buildXMLTree(tokens []xmlToken) []*xmlElement {
	var stack []*xmlElement
	var roots []*xmlElement

	for _, tok := range tokens {
		switch tok.kind {
		case xmlTokenStart:
			elem := &xmlElement{name: tok.text, attrs: tok.attrs}
			if len(stack) == 0 {
				roots = append(roots, elem)
			} else {
				parent := stack[len(stack)-1]
				parent.children = append(parent.children, elem)
			}
			stack = append(stack, elem)

		case xmlTokenEnd:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}

		case xmlTokenText:
			if len(stack) == 0 {
				continue
			}
			current := stack[len(stack)-1]
			current.text += strings.TrimSpace(tok.text)
			current.hasText = true

		case xmlTokenComment:
			if len(stack) == 0 {
				continue
			}
			current := stack[len(stack)-1]
			current.comments = append(current.comments, tok.text)
		}
	}

	return roots
}

// formatXML 美化 XML。
//
// 只有**纯文本**元素保持内联（`<a>1</a>`）：
// 把文本换到下一行会在元素内容里插入空白，
// 等于**改写**了数据。
func formatXML(tokens []xmlToken, indent int, keepComments bool) string {
	pad := indentString(indent)
	var buf bytes.Buffer

	for _, elem := range buildXMLTree(tokens) {
		writeXMLElement(&buf, elem, pad, keepComments, 0)
	}

	return strings.TrimRight(buf.String(), "\n")
}

// writeXMLElement 递归输出 XML 元素。
func writeXMLElement(buf *bytes.Buffer, elem *xmlElement, pad string, keepComments bool, depth int) {
	prefix := strings.Repeat(pad, depth)

	// 纯文本元素：内联输出。
	if len(elem.children) == 0 {
		buf.WriteString(prefix + "<" + elem.name + renderXMLAttrs(elem.attrs) + ">")
		if elem.hasText {
			buf.WriteString(escapeXMLText(elem.text))
		}
		buf.WriteString("</" + elem.name + ">")
		buf.WriteString("\n")
		return
	}

	buf.WriteString(prefix + "<" + elem.name + renderXMLAttrs(elem.attrs) + ">")
	buf.WriteString("\n")

	if elem.hasText {
		buf.WriteString(strings.Repeat(pad, depth+1))
		buf.WriteString(escapeXMLText(elem.text))
		buf.WriteString("\n")
	}

	for _, comment := range elem.comments {
		if !keepComments {
			continue
		}
		buf.WriteString(strings.Repeat(pad, depth+1))
		buf.WriteString("<!--" + comment + "-->")
		buf.WriteString("\n")
	}

	for _, child := range elem.children {
		writeXMLElement(buf, child, pad, keepComments, depth+1)
	}

	buf.WriteString(prefix + "</" + elem.name + ">")
	buf.WriteString("\n")
}

// minifyXML 压缩 XML：去掉标签之间的空白。
func minifyXML(tokens []xmlToken) string {
	var buf bytes.Buffer

	for _, tok := range tokens {
		switch tok.kind {
		case xmlTokenStart:
			buf.WriteString("<" + tok.text + renderXMLAttrs(tok.attrs) + ">")
		case xmlTokenEnd:
			buf.WriteString("</" + tok.text + ">")
		case xmlTokenText:
			buf.WriteString(strings.TrimSpace(tok.text))
		case xmlTokenComment:
			buf.WriteString("<!--" + tok.text + "-->")
		case xmlTokenDirective:
			buf.WriteString("<?" + tok.text + "?>")
		}
	}

	return buf.String()
}

// renderXMLAttrs 渲染属性列表。
func renderXMLAttrs(attrs []xmlAttr) string {
	if len(attrs) == 0 {
		return ""
	}

	var b strings.Builder
	for _, a := range attrs {
		b.WriteString(" ")
		b.WriteString(a.Name)
		b.WriteString(`="`)
		b.WriteString(escapeXMLAttr(a.Value))
		b.WriteString(`"`)
	}
	return b.String()
}

// escapeXMLAttr 转义属性值里的特殊字符。
func escapeXMLAttr(s string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
	)
	return replacer.Replace(s)
}

// escapeXMLText 转义文本内容里的特殊字符。
func escapeXMLText(s string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
	)
	return replacer.Replace(s)
}

// xmlSyntaxError 把 XML 解析错误转成带行列的结构化错误。
func xmlSyntaxError(err error) SyntaxError {
	se := SyntaxError{Message: "invalid XML"}

	var syntaxErr *xml.SyntaxError
	if errors.As(err, &syntaxErr) {
		se.Line = syntaxErr.Line
	}
	return se
}

// actionExtractXML 是 xml-format 的「提取文本」动作。
//
// 它与 `format` / `minify` / `validate` 并列：产出的是**纯文本**，
// 不含任何标记。
const actionExtractXML = "extract"

// xmlFormatActions 返回 xml-format 支持的操作名（顺序稳定）。
func xmlFormatActions() []string {
	return []string{ActionFormat, ActionMinify, ActionValidate, actionExtractXML}
}

// validateXMLAction 校验 xml-format 的操作名。
//
// 与通用校验的区别只在 `extract`。
func validateXMLAction(raw string) error {
	switch raw {
	case "", ActionFormat, ActionMinify, ActionValidate, actionExtractXML:
		return nil
	default:
		return tools.InvalidField("action", xmlFormatActions(), raw)
	}
}

// errXMLDoctype 表示文档里带了 DOCTYPE 声明。
//
// DOCTYPE 是 XXE 的入口：提取动作**拒绝**这类文档，
// 而不是把声明悄悄丢掉——丢掉会让调用方误以为文档里没有它。
var errXMLDoctype = errors.New("DOCTYPE is not supported")

// xmlExtractFrame 是提取过程中的一个元素帧。
type xmlExtractFrame struct {
	// name 是元素名。
	name string
	// attrs 是属性列表（有序）。
	attrs []xmlAttr
	// parts 是元素内容的有序片段（自身文本与子元素交错）。
	parts []xmlExtractPart
}

// xmlExtractPart 是元素内容的一段。
type xmlExtractPart struct {
	// text 是自身文本片段。
	text string
	// lines 是子元素贡献的行。
	lines []string
	// child 标记该片段来自子元素。
	child bool
}

// appendText 追加自身文本片段。
//
// 相邻的文本片段合并成一段：它们之间只有实体引用或换行，
// 语义上仍是一段文本。
func (f *xmlExtractFrame) appendText(text string) {
	if n := len(f.parts); n > 0 && !f.parts[n-1].child {
		f.parts[n-1].text += text
		return
	}
	f.parts = append(f.parts, xmlExtractPart{text: text})
}

// lines 返回元素贡献的行。
//
// 规则（稳定格式）：
//   - 自身文本按文档顺序逐段成行，与子元素的行交错；
//   - 属性后缀附在**第一段**非空自身文本之后；
//   - 元素没有自身文本但带属性时，属性单独成行并排在子元素之前。
func (f *xmlExtractFrame) lines(includeAttributes bool) []string {
	var out []string

	suffix := ""
	if includeAttributes && len(f.attrs) > 0 {
		suffix = " " + renderXMLExtractAttrs(f.attrs)
	}

	attached := false
	for _, part := range f.parts {
		if part.child {
			out = append(out, part.lines...)
			continue
		}
		text := collapseXMLWhitespace(part.text)
		if text == "" {
			continue
		}
		if suffix != "" && !attached {
			text += suffix
			attached = true
		}
		out = append(out, text)
	}

	if suffix != "" && !attached {
		out = append([]string{strings.TrimSpace(suffix)}, out...)
	}

	return out
}

// extractXMLFormat 从 XML 里提取纯文本。
//
// 语义（稳定格式）：
//   - 文本按文档顺序逐行输出，行之间用换行分隔；
//   - CDATA 段**保留**为文本内容；
//   - 处理指令（含 XML 声明）与注释**丢弃**并计数；
//   - DOCTYPE 声明**拒绝**：返回 valid=false 与原因。
func extractXMLFormat(source string, tokens []xmlToken, includeAttributes bool) XMLFormatResult {
	text, pis, comments, err := extractXMLText(tokens, includeAttributes)
	if err != nil {
		se := SyntaxError{Message: err.Error(), Line: xmlDoctypeLine(source)}
		return XMLFormatResult{Output: "", Valid: false, Error: &se}
	}

	return XMLFormatResult{
		Valid:                         true,
		Text:                          text,
		SkippedProcessingInstructions: pis,
		SkippedComments:               comments,
	}
}

// extractXMLText 从 token 流里提取纯文本。
//
// 返回提取出的文本、丢弃的处理指令数、丢弃的注释数；
// 遇到 DOCTYPE 声明时返回 errXMLDoctype。
func extractXMLText(tokens []xmlToken, includeAttributes bool) (string, int, int, error) {
	var stack []*xmlExtractFrame
	var roots []xmlExtractPart

	pis := 0
	comments := 0

	for _, tok := range tokens {
		switch tok.kind {
		case xmlTokenStart:
			stack = append(stack, &xmlExtractFrame{name: tok.text, attrs: tok.attrs})

		case xmlTokenEnd:
			if len(stack) == 0 {
				continue
			}
			frame := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			part := xmlExtractPart{child: true, lines: frame.lines(includeAttributes)}
			if len(stack) == 0 {
				roots = append(roots, part)
			} else {
				parent := stack[len(stack)-1]
				parent.parts = append(parent.parts, part)
			}

		case xmlTokenText:
			if len(stack) == 0 {
				continue
			}
			stack[len(stack)-1].appendText(tok.text)

		case xmlTokenComment:
			comments++

		case xmlTokenDirective:
			if !tok.procInst {
				return "", pis, comments, errXMLDoctype
			}
			pis++
		}
	}

	var lines []string
	for _, root := range roots {
		lines = append(lines, root.lines...)
	}

	return strings.Join(lines, "\n"), pis, comments, nil
}

// renderXMLExtractAttrs 渲染提取文本里的属性后缀。
//
// 格式：`{name="value", other="value"}`。
func renderXMLExtractAttrs(attrs []xmlAttr) string {
	var b strings.Builder
	b.WriteString("{")
	for i, a := range attrs {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(a.Name)
		b.WriteString(`="`)
		b.WriteString(escapeXMLAttr(a.Value))
		b.WriteString(`"`)
	}
	b.WriteString("}")
	return b.String()
}

// collapseXMLWhitespace 把连续空白折叠成单个空格并去掉首尾空白。
func collapseXMLWhitespace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// xmlDoctypeLine 返回 DOCTYPE 声明所在的行号（从 1 开始）；找不到时返回 0。
func xmlDoctypeLine(text string) int {
	index := strings.Index(text, "<!DOCTYPE")
	if index < 0 {
		return 0
	}
	return strings.Count(text[:index], "\n") + 1
}
