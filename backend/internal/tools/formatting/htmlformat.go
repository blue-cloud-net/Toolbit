package formatting

import (
	"bytes"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// HTMLFormatRequest 是 html-format 工具的请求。
type HTMLFormatRequest struct {
	// Input 是待处理的 HTML 文本。
	Input TextInput `json:"input"`
	// Action 是 format、minify 或 validate。
	Action string `json:"action"`
	// Indent 是缩进宽度；默认 2。
	Indent int `json:"indent"`
	// RemoveComments 是否移除注释；缺省为 false，即保留注释。
	//
	// 条件注释（`<!--[if IE]>…<![endif]-->`）**始终保留**：
	// 它里面装的是标记，删掉会改变旧版浏览器的渲染结果。
	RemoveComments bool `json:"removeComments"`
}

// HTMLFormatResult 是 html-format 工具的响应。
type HTMLFormatResult struct {
	// Output 是处理结果；validate 时为空串。
	Output string `json:"output"`
	// Valid 是内容是否合法。
	Valid bool `json:"valid"`
	// Error 是语法错误的位置与原因；合法时为 nil。
	Error *SyntaxError `json:"error,omitempty"`
}

// HTMLFormat 美化、压缩或校验 HTML。
//
// 用 `x/net/html` 解析：它是容错解析器，会自动补全未闭合的标签，
// 因此**几乎不会**报语法错误——`validate` 的结论是「能否解析出结构」。
//
// 解析走 **fragment** 模式：不会给输入硬套上 `<html><head><body>`，
// 因为那等于往用户的内容里插入元素。
//
// `RemoveComments` 打开时移除普通注释；条件注释**保留**，
// 因为它里面装的是标记，删掉会改变旧版浏览器的渲染结果。
//
// 输出**不是**净化结果：格式化后的 HTML **不要**直接嵌入网页，
// 需要净化请另行处理。
func HTMLFormat(req *HTMLFormatRequest) (HTMLFormatResult, error) {
	if err := req.Validate(); err != nil {
		return HTMLFormatResult{}, err
	}

	text, err := req.Input.Text()
	if err != nil {
		return HTMLFormatResult{}, err
	}

	context := &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, parseErr := html.ParseFragment(strings.NewReader(text), context)
	if parseErr != nil {
		se := SyntaxError{Message: "invalid HTML"}
		return HTMLFormatResult{Output: "", Valid: false, Error: &se}, nil
	}

	if action(req.Action) == ActionValidate {
		return HTMLFormatResult{Valid: true}, nil
	}

	// 顶层节点之间没有兄弟链接（html.ParseFragment 的行为），
	// 而「内联元素之间的空白」必须靠兄弟关系判断。
	linkSiblings(nodes)

	var out string
	writer := &htmlWriter{removeComments: req.RemoveComments}
	switch action(req.Action) {
	case ActionMinify:
		out = writer.minify(nodes)
	default:
		out = writer.format(nodes, indentWidth(req.Indent))
	}

	return HTMLFormatResult{Output: out, Valid: true}, nil
}

// Validate 做字段级校验。
func (r *HTMLFormatRequest) Validate() error {
	if err := validateAction(r.Action); err != nil {
		return err
	}
	if err := validateIndent(r.Indent); err != nil {
		return err
	}
	return r.Input.Validate("input")
}

// voidElements 是没有结束标签的 HTML 元素。
var voidElements = map[atom.Atom]bool{
	atom.Area:   true,
	atom.Base:   true,
	atom.Br:     true,
	atom.Col:    true,
	atom.Embed:  true,
	atom.Hr:     true,
	atom.Img:    true,
	atom.Input:  true,
	atom.Link:   true,
	atom.Meta:   true,
	atom.Param:  true,
	atom.Source: true,
	atom.Track:  true,
	atom.Wbr:    true,
}

// htmlWriter 是写出 HTML 时的选项集合。
//
// 写出的策略（缩进、空白处理）由节点自身决定，
// 这里只放**由调用方选择**的开关。
type htmlWriter struct {
	// removeComments 是否移除注释。
	removeComments bool
}

// format 美化 HTML。
func (w *htmlWriter) format(nodes []*html.Node, indent int) string {
	pad := indentString(indent)
	var buf bytes.Buffer

	for _, node := range nodes {
		w.writeNode(&buf, node, pad, 0, atom.Body, htmlHasMixedContent(nodes))
	}

	return strings.TrimRight(buf.String(), "\n")
}

// HTML 元素的内容语义分组。
//
// 同一段文本在不同父元素下语义不同：统一地「去空白 + 转义」会
// 改变脚本内容与展示结果，因此必须按父元素区分。
var (
	// htmlRawTextElements 的内容是**原始文本**：
	// 不能转义，也不能加换行（换行会改变脚本内容）。
	htmlRawTextElements = map[atom.Atom]bool{
		atom.Script: true,
		atom.Style:  true,
	}

	// htmlRCDATAElements 的内容是**文本**：
	// 需要转义，但空白必须原样保留。
	htmlRCDATAElements = map[atom.Atom]bool{
		atom.Textarea: true,
		atom.Title:    true,
	}

	// htmlPreserveWhitespaceElements 的空白必须原样保留。
	htmlPreserveWhitespaceElements = map[atom.Atom]bool{
		atom.Pre: true,
	}

	// htmlInlineElements 是**内联**元素：
	// 它们之间的空白有意义，不能拆行、也不能裁掉。
	htmlInlineElements = map[atom.Atom]bool{
		atom.A: true, atom.Abbr: true, atom.B: true, atom.Bdi: true,
		atom.Bdo: true, atom.Cite: true, atom.Code: true, atom.Data: true,
		atom.Dfn: true, atom.Em: true, atom.I: true, atom.Kbd: true,
		atom.Mark: true, atom.Q: true, atom.Ruby: true, atom.S: true,
		atom.Samp: true, atom.Small: true, atom.Span: true, atom.Strong: true,
		atom.Sub: true, atom.Sup: true, atom.Time: true, atom.U: true,
		atom.Var: true,
	}
)

// writeNode 递归写出 HTML 节点。
//
// parent 是父元素的 atom：文本的语义取决于父元素。
// inlineMode 为真时整个子树保持在一行内（内联上下文）。
func (w *htmlWriter) writeNode(buf *bytes.Buffer, node *html.Node, pad string, depth int,
	parent atom.Atom, inlineMode bool) {
	switch node.Type {
	case html.TextNode:
		writeHTMLText(buf, node, pad, depth, parent, inlineMode)

	case html.CommentNode:
		if w.removeComments && !htmlKeepComment(node.Data) {
			return
		}
		buf.WriteString(strings.Repeat(pad, depth))
		buf.WriteString("<!--" + strings.TrimSpace(node.Data) + "-->")
		if !inlineMode {
			buf.WriteString("\n")
		}

	case html.DoctypeNode:
		buf.WriteString(strings.Repeat(pad, depth))
		buf.WriteString("<!DOCTYPE " + strings.TrimSpace(node.Data) + ">")
		if !inlineMode {
			buf.WriteString("\n")
		}

	case html.ElementNode:
		w.writeElement(buf, node, pad, depth, inlineMode)

	case html.DocumentNode:
		for _, child := range childNodes(node) {
			w.writeNode(buf, child, pad, depth, parent, inlineMode)
		}
	}
}

// htmlKeepComment 判断注释是否必须保留。
//
// 条件注释（`<!--[if IE]>…<![endif]-->` 与 `<![if !IE]>`）里装的是**标记**，
// 删掉它会改变旧版浏览器的渲染结果，因此移除注释时也要保留。
func htmlKeepComment(data string) bool {
	trimmed := strings.TrimSpace(data)
	return strings.HasPrefix(trimmed, "[if") || strings.HasPrefix(trimmed, "[endif")
}

// writeHTMLText 写出文本节点。
func writeHTMLText(buf *bytes.Buffer, node *html.Node, pad string, depth int,
	parent atom.Atom, inlineMode bool) {
	switch {
	case htmlRawTextElements[parent]:
		// 原始文本（script / style）：原样写出，不转义也不加换行。
		buf.WriteString(node.Data)
		return

	case htmlRCDATAElements[parent], htmlPreserveWhitespaceElements[parent]:
		// 空白敏感（pre / textarea / title）：保留全部空白。
		if node.Data == "" {
			return
		}
		buf.WriteString(escapeHTMLText(node.Data))
		return

	case htmlInlineElements[parent]:
		// 内联元素里的首尾空白有意义：原样保留。
		buf.WriteString(escapeHTMLText(node.Data))
		return

	case inlineMode:
		// 混合文本与空白敏感子树里的空白属于内容。
		buf.WriteString(escapeHTMLText(node.Data))
		return
	}

	if strings.TrimSpace(node.Data) == "" {
		// 纯空白文本：只有相邻兄弟是内联元素时才必须保留
		// （内联元素之间的空格会影响展示结果）。
		if !hasInlineSibling(node) {
			return
		}
		buf.WriteString(strings.Repeat(pad, depth))
		buf.WriteString(node.Data)
		buf.WriteString("\n")
		return
	}

	// 首尾空白：相邻内联元素一侧的空白必须保留。
	lead, core, trail := splitEdgeWhitespace(node.Data)
	if !prevIsInline(node) {
		lead = ""
	}
	if !nextIsInline(node) {
		trail = ""
	}

	buf.WriteString(strings.Repeat(pad, depth))
	buf.WriteString(lead + escapeHTMLText(core) + trail)
	buf.WriteString("\n")
}

// hasInlineSibling 判断文本节点的前后兄弟里是否有内联元素。
func hasInlineSibling(node *html.Node) bool {
	for _, sibling := range []*html.Node{node.PrevSibling, node.NextSibling} {
		if sibling == nil {
			continue
		}
		if sibling.Type == html.ElementNode && htmlInlineElements[sibling.DataAtom] {
			return true
		}
	}
	return false
}

// splitEdgeWhitespace 拆出文本首尾的空白。
func splitEdgeWhitespace(text string) (lead, core, trail string) {
	left := strings.TrimLeft(text, " \t\r\n\f")
	core = strings.TrimRight(left, " \t\r\n\f")
	lead = text[:len(text)-len(left)]
	trail = left[len(core):]
	return lead, core, trail
}

// prevIsInline 判断前一个兄弟是否是内联元素。
func prevIsInline(node *html.Node) bool {
	sibling := node.PrevSibling
	return sibling != nil && sibling.Type == html.ElementNode &&
		htmlInlineElements[sibling.DataAtom]
}

// nextIsInline 判断后一个兄弟是否是内联元素。
func nextIsInline(node *html.Node) bool {
	sibling := node.NextSibling
	return sibling != nil && sibling.Type == html.ElementNode &&
		htmlInlineElements[sibling.DataAtom]
}

// linkSiblings 把同一父节点下的子节点互相关联。
//
// html.ParseFragment 返回的顶层节点之间没有兄弟链接，
// 而判断「内联元素之间的空白」需要它们。
func linkSiblings(children []*html.Node) {
	for i, node := range children {
		if node == nil {
			continue
		}
		if i > 0 {
			node.PrevSibling = children[i-1]
		}
		if i+1 < len(children) {
			node.NextSibling = children[i+1]
		}
	}
}

// childNodes 返回节点的子节点列表，并补齐兄弟链接。
func childNodes(node *html.Node) []*html.Node {
	children := make([]*html.Node, 0, 8)
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		children = append(children, child)
	}
	linkSiblings(children)
	return children
}

// writeElement 写出元素节点。
func (w *htmlWriter) writeElement(buf *bytes.Buffer, node *html.Node, pad string, depth int,
	inlineMode bool) {
	raw := htmlRawTextElements[node.DataAtom]
	preserve := htmlPreserveWhitespaceElements[node.DataAtom] ||
		htmlRCDATAElements[node.DataAtom]
	// 元素自身是否保持内联：显式内联元素、只含文本的元素，
	// 或已经处于内联上下文中。
	selfInline := inlineMode || htmlInlineElements[node.DataAtom] ||
		htmlHasOnlyText(node) || htmlHasMixedContent(childNodes(node))

	if !inlineMode {
		buf.WriteString(strings.Repeat(pad, depth))
	}
	buf.WriteString("<" + node.Data)
	for _, attr := range node.Attr {
		buf.WriteString(" " + attr.Key)
		if attr.Val != "" {
			buf.WriteString(`="` + escapeHTMLAttr(attr.Val) + `"`)
		}
	}
	buf.WriteString(">")
	writeHTMLLeadingNewline(buf, node)

	switch {
	case raw:
		// 原始文本：内容原样写出，不加换行与缩进。
		for _, child := range childNodes(node) {
			if child.Type == html.TextNode {
				buf.WriteString(child.Data)
			}
		}

	case preserve:
		// 空白敏感：内容紧跟开始标签，不加换行与缩进。
		for _, child := range childNodes(node) {
			w.writeNode(buf, child, "", 0, node.DataAtom, true)
		}

	case selfInline:
		// 内联：子节点也保持内联，不换行。
		for _, child := range childNodes(node) {
			w.writeNode(buf, child, "", 0, node.DataAtom, true)
		}

	default:
		buf.WriteString("\n")
		for _, child := range childNodes(node) {
			w.writeNode(buf, child, pad, depth+1, node.DataAtom, false)
		}
		buf.WriteString(strings.Repeat(pad, depth))
	}

	if !voidElements[node.DataAtom] {
		buf.WriteString("</" + node.Data + ">")
	}
	if !inlineMode {
		buf.WriteString("\n")
	}
}

// htmlHasOnlyText 判断元素是否只包含文本内容。
//
// 这类元素（如 `<p>hello</p>`）输出时保持内联：
// 换行会在元素内容里插入空白，等于**改写**了数据。
func htmlHasOnlyText(node *html.Node) bool {
	hasChild := false
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.TextNode {
			if strings.TrimSpace(child.Data) == "" {
				continue
			}
			hasChild = true
			continue
		}
		return false
	}
	return hasChild
}

// minify 压缩 HTML：去掉标签之间的空白。
func (w *htmlWriter) minify(nodes []*html.Node) string {
	var buf bytes.Buffer
	for _, node := range nodes {
		w.writeMinified(&buf, node, atom.Body)
	}
	return buf.String()
}

// writeMinified 递归写出压缩后的 HTML 节点。
//
// parent 是父元素的 atom：原始文本与空白敏感的元素内容不能动。
func (w *htmlWriter) writeMinified(buf *bytes.Buffer, node *html.Node, parent atom.Atom) {
	switch node.Type {
	case html.TextNode:
		switch {
		case htmlRawTextElements[parent]:
			// 原始文本：原样写出。
			buf.WriteString(node.Data)
		case htmlRCDATAElements[parent], htmlPreserveWhitespaceElements[parent], htmlInlineElements[parent], htmlInPreservedSubtree(node):
			// 空白敏感：保留全部空白。
			buf.WriteString(escapeHTMLText(node.Data))
		default:
			// 仅移除纯块级子树之间的空白；混合内容保留文本。
			if strings.TrimSpace(node.Data) != "" || hasInlineSibling(node) ||
				(node.Parent != nil && htmlHasMixedContent(childNodes(node.Parent))) {
				buf.WriteString(escapeHTMLText(node.Data))
			}
		}

	case html.CommentNode:
		if w.removeComments && !htmlKeepComment(node.Data) {
			return
		}
		buf.WriteString("<!--" + strings.TrimSpace(node.Data) + "-->")

	case html.DoctypeNode:
		buf.WriteString("<!DOCTYPE " + strings.TrimSpace(node.Data) + ">")

	case html.ElementNode:
		buf.WriteString("<" + node.Data)
		for _, attr := range node.Attr {
			buf.WriteString(" " + attr.Key)
			if attr.Val != "" {
				buf.WriteString(`="` + escapeHTMLAttr(attr.Val) + `"`)
			}
		}
		buf.WriteString(">")
		writeHTMLLeadingNewline(buf, node)

		for _, child := range childNodes(node) {
			w.writeMinified(buf, child, node.DataAtom)
		}

		if !voidElements[node.DataAtom] {
			buf.WriteString("</" + node.Data + ">")
		}

	case html.DocumentNode:
		for _, child := range childNodes(node) {
			w.writeMinified(buf, child, parent)
		}
	}
}

// escapeHTMLAttr 转义 HTML 属性值里的特殊字符。
func escapeHTMLAttr(s string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
	)
	return replacer.Replace(s)
}

// escapeHTMLText 转义 HTML 文本内容里的特殊字符。
func escapeHTMLText(s string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
	)
	return replacer.Replace(s)
}

// htmlHasMixedContent 标记直接含文本或内联元素的子树，防止缩进拆开连续文本。
func htmlHasMixedContent(nodes []*html.Node) bool {
	for _, node := range nodes {
		if node.Type == html.TextNode && strings.TrimSpace(node.Data) != "" {
			return true
		}
		if node.Type == html.ElementNode && htmlInlineElements[node.DataAtom] {
			return true
		}
	}
	return false
}

// writeHTMLLeadingNewline 补偿 HTML 解析器对特定元素首个换行的忽略。
func writeHTMLLeadingNewline(buf *bytes.Buffer, node *html.Node) {
	if node.DataAtom != atom.Pre && node.DataAtom != atom.Textarea && node.DataAtom != atom.Listing {
		return
	}
	if child := node.FirstChild; child != nil && child.Type == html.TextNode && strings.HasPrefix(child.Data, "\n") {
		buf.WriteByte('\n')
	}
}

// htmlInPreservedSubtree 使 pre 等元素内部的深层后代也保留空白。
func htmlInPreservedSubtree(node *html.Node) bool {
	for parent := node.Parent; parent != nil; parent = parent.Parent {
		if htmlPreserveWhitespaceElements[parent.DataAtom] {
			return true
		}
	}
	return false
}
