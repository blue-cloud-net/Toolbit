package formatting

import (
	"bytes"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// HTMLFormatRequest 是 html-format 工具的请求。
type HTMLFormatRequest struct {
	// Input 是待处理的 HTML 文本。
	Input TextInput `json:"input"`
	// Action 是 format、minify、validate 或 extract。
	Action string `json:"action"`
	// Indent 是缩进宽度；默认 2。
	Indent int `json:"indent"`
	// RemoveComments 是否移除注释；缺省为 false，即保留注释。
	//
	// 条件注释（`<!--[if IE]>…<![endif]-->`）**始终保留**：
	// 它里面装的是标记，删掉会改变旧版浏览器的渲染结果。
	RemoveComments bool `json:"removeComments"`
	// IncludeLinks 是否把 `<a href>` 的地址附到链接文字后；缺省为 false。
	//
	// 只在 `extract` 时生效：地址以 ` [地址]` 的形式追加在链接文字之后。
	IncludeLinks bool `json:"includeLinks"`
	// BlockSeparator 是块级元素之间的分隔方式；缺省为 blankLine。
	//
	// 只在 `extract` 时生效。取值：blankLine（空一行）/ newline（单个换行）/
	// space（单个空格）。非法值返回 INVALID_FIELD。
	BlockSeparator string `json:"blockSeparator"`
	// PreservePre 是否保留 `<pre>` 内的原始换行与空白；缺省为 false。
	//
	// 只在 `extract` 时生效：缺省时 `<pre>` 的内容被压成一行。
	PreservePre bool `json:"preservePre"`
}

// HTMLFormatResult 是 html-format 工具的响应。
type HTMLFormatResult struct {
	// Output 是处理结果；validate 时为空串。
	Output string `json:"output"`
	// Valid 是内容是否合法。
	Valid bool `json:"valid"`
	// Error 是语法错误的位置与原因；合法时为 nil。
	Error *SyntaxError `json:"error,omitempty"`
	// Text 是提取出的纯文本；extract 时填充，其余动作为空串。
	Text string `json:"text,omitempty"`
	// SkippedScriptBlocks 是 extract 时跳过的 `<script>` 块数。
	SkippedScriptBlocks int `json:"skippedScriptBlocks,omitempty"`
	// SkippedStyleBlocks 是 extract 时跳过的 `<style>` 块数。
	SkippedStyleBlocks int `json:"skippedStyleBlocks,omitempty"`
	// SkippedComments 是 extract 时跳过的注释数。
	SkippedComments int `json:"skippedComments,omitempty"`
}

// HTMLFormat 美化、压缩、校验或提取 HTML。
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
// `extract` 从解析树里提取可见文本：`script` / `style` 子树整体跳过
// （**不执行**、不进入结果），注释跳过，实体由解析器解码，
// 块级元素之间按 `BlockSeparator` 分隔。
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

	if action(req.Action) == actionExtractHTML {
		content, scripts, styles, comments := extractHTMLText(
			nodes,
			htmlSeparatorText(req.BlockSeparator),
			req.IncludeLinks,
			req.PreservePre,
		)
		return HTMLFormatResult{
			Valid:               true,
			Text:                content,
			SkippedScriptBlocks: scripts,
			SkippedStyleBlocks:  styles,
			SkippedComments:     comments,
		}, nil
	}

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
	if err := validateHTMLAction(r.Action); err != nil {
		return err
	}
	if err := validateIndent(r.Indent); err != nil {
		return err
	}
	if err := validateHTMLBlockSeparator(r.BlockSeparator); err != nil {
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

// actionExtractHTML 是 html-format 的「提取文本」动作。
//
// 它与 `format` / `minify` / `validate` 并列：产出的是**纯文本**，
// 不含任何标记。
const actionExtractHTML = "extract"

// extract 动作支持的块分隔方式。
const (
	// htmlSeparatorBlankLine 块之间空一行。
	htmlSeparatorBlankLine = "blankLine"
	// htmlSeparatorNewline 块之间单个换行。
	htmlSeparatorNewline = "newline"
	// htmlSeparatorSpace 块之间单个空格。
	htmlSeparatorSpace = "space"
)

// htmlFormatActions 返回 html-format 支持的操作名（顺序稳定）。
func htmlFormatActions() []string {
	return []string{ActionFormat, ActionMinify, ActionValidate, actionExtractHTML}
}

// validateHTMLAction 校验 html-format 的操作名。
//
// 与通用校验的区别只在 `extract`：只有 HTML 需要「把正文取出来」的能力。
func validateHTMLAction(raw string) error {
	switch raw {
	case "", ActionFormat, ActionMinify, ActionValidate, actionExtractHTML:
		return nil
	default:
		return tools.InvalidField("action", htmlFormatActions(), raw)
	}
}

// htmlBlockSeparators 返回受支持的块分隔方式（顺序稳定）。
func htmlBlockSeparators() []string {
	return []string{htmlSeparatorBlankLine, htmlSeparatorNewline, htmlSeparatorSpace}
}

// validateHTMLBlockSeparator 校验块分隔方式。
//
// 缺省（空串）按 blankLine 处理；其它取值一律拒绝，
// 不给「拼出来的分隔符」留下歧义。
func validateHTMLBlockSeparator(raw string) error {
	switch raw {
	case "", htmlSeparatorBlankLine, htmlSeparatorNewline, htmlSeparatorSpace:
		return nil
	default:
		return tools.InvalidField("blockSeparator", htmlBlockSeparators(), raw)
	}
}

// htmlSeparatorText 把块分隔方式映射成实际写入的分隔文本。
func htmlSeparatorText(name string) string {
	switch name {
	case htmlSeparatorNewline:
		return "\n"
	case htmlSeparatorSpace:
		return " "
	default:
		return "\n\n"
	}
}

// htmlBlockElements 是块级元素：它们的内容与相邻内容之间要插入分隔符。
//
// 内联元素（`htmlInlineElements`）之间**不**插入分隔符——
// 那样会把一句话拆开。
var htmlBlockElements = map[atom.Atom]bool{
	atom.Address: true, atom.Article: true, atom.Aside: true,
	atom.Blockquote: true, atom.Body: true, atom.Caption: true,
	atom.Center: true, atom.Colgroup: true, atom.Dd: true,
	atom.Details: true, atom.Dialog: true, atom.Dir: true,
	atom.Div: true, atom.Dl: true, atom.Dt: true, atom.Fieldset: true,
	atom.Figcaption: true, atom.Figure: true, atom.Footer: true,
	atom.Form: true, atom.H1: true, atom.H2: true, atom.H3: true,
	atom.H4: true, atom.H5: true, atom.H6: true, atom.Header: true,
	atom.Hgroup: true, atom.Hr: true, atom.Html: true, atom.Legend: true,
	atom.Li: true, atom.Main: true, atom.Menu: true, atom.Nav: true,
	atom.Ol: true, atom.P: true, atom.Pre: true, atom.Section: true,
	atom.Summary: true, atom.Table: true, atom.Tbody: true,
	atom.Td: true, atom.Tfoot: true, atom.Th: true, atom.Thead: true,
	atom.Tr: true, atom.Ul: true,
}

// htmlTextMode 是提取过程中的文本写入模式。
type htmlTextMode int

const (
	// htmlModeNormal 普通文本：折叠空白，首尾按内联规则裁剪。
	htmlModeNormal htmlTextMode = iota
	// htmlModePreRaw `<pre>` 原样保留空白与换行。
	htmlModePreRaw
)

// htmlTextExtractor 是 HTML 文本提取器。
//
// 它按**文档顺序**走一遍解析树，把可见文本拼成纯文本：
//
//   - `script` / `style` 子树整体跳过（**不执行**、不进入结果），只计数；
//   - 注释跳过，只计数；
//   - 实体由解析器解码（`&amp;` → `&`）；
//   - 块级元素之间插入分隔符（由调用方给定）；
//   - `includeLinks` 打开时把 `<a href>` 的地址以 ` [地址]` 附在文字后。
type htmlTextExtractor struct {
	// separator 是块级元素之间的分隔文本。
	separator string
	// includeLinks 是否把链接地址附到文字后。
	includeLinks bool
	// preservePre 是否保留 `<pre>` 内的原始空白。
	preservePre bool
	// mode 是当前的文本写入模式。
	mode htmlTextMode

	// buf 是已写出的正文。
	buf strings.Builder
	// pending 表示下一个写入前要先补一个分隔符。
	pending bool

	// scriptBlocks 是跳过的 `<script>` 块数。
	scriptBlocks int
	// styleBlocks 是跳过的 `<style>` 块数。
	styleBlocks int
	// comments 是跳过的注释数。
	comments int
}

// extractHTMLText 从解析后的节点里提取纯文本。
//
// 返回正文、被跳过的 script 块数、style 块数与注释数。
func extractHTMLText(nodes []*html.Node, separator string, includeLinks, preservePre bool) (string, int, int, int) {
	e := &htmlTextExtractor{
		separator:    separator,
		includeLinks: includeLinks,
		preservePre:  preservePre,
		mode:         htmlModeNormal,
	}
	for _, node := range nodes {
		e.walk(node)
	}
	return strings.TrimSpace(e.buf.String()), e.scriptBlocks, e.styleBlocks, e.comments
}

// walk 递归走节点。
func (e *htmlTextExtractor) walk(node *html.Node) {
	switch node.Type {
	case html.TextNode:
		e.writeTextNode(node)

	case html.CommentNode:
		// 注释不进正文，只计数。
		e.comments++

	case html.DoctypeNode:
		// DOCTYPE 不进正文。

	case html.ElementNode:
		e.walkElement(node)

	case html.DocumentNode:
		for _, child := range childNodes(node) {
			e.walk(child)
		}
	}
}

// walkElement 处理元素节点。
func (e *htmlTextExtractor) walkElement(node *html.Node) {
	switch node.DataAtom {
	case atom.Script:
		// script 子树整体跳过：不执行、不进正文，只计数。
		e.scriptBlocks++
		return
	case atom.Style:
		e.styleBlocks++
		return
	case atom.Pre:
		e.writePre(node)
		return
	}

	block := htmlBlockElements[node.DataAtom]
	if block {
		e.breakBlock()
	}

	for _, child := range childNodes(node) {
		e.walk(child)
	}

	if e.includeLinks && node.DataAtom == atom.A {
		if href := htmlAttrValue(node, "href"); href != "" {
			e.write(" [" + href + "]")
		}
	}

	if block {
		e.breakBlock()
	}
}

// writePre 处理 `<pre>`。
//
// `preservePre` 打开时原样保留内部的换行与空白；
// 缺省时把整段内容压成一行。
func (e *htmlTextExtractor) writePre(node *html.Node) {
	e.breakBlock()

	if e.preservePre {
		previous := e.mode
		e.mode = htmlModePreRaw
		for _, child := range childNodes(node) {
			e.walk(child)
		}
		e.mode = previous
		e.breakBlock()
		return
	}

	// 压成一行：先收集整棵子树的文本，再折叠空白。
	var raw strings.Builder
	e.collectHTMLText(node, &raw)
	e.write(collapseHTMLWhitespace(raw.String()))
	e.breakBlock()
}

// collectHTMLText 收集子树里的文本。
//
// `script` / `style` 子树跳过（不进入文本），但仍然计数。
func (e *htmlTextExtractor) collectHTMLText(node *html.Node, buf *strings.Builder) {
	for _, child := range childNodes(node) {
		switch child.Type {
		case html.TextNode:
			buf.WriteString(child.Data)
		case html.CommentNode:
			e.comments++
		case html.ElementNode:
			switch child.DataAtom {
			case atom.Script:
				e.scriptBlocks++
				continue
			case atom.Style:
				e.styleBlocks++
				continue
			}
			e.collectHTMLText(child, buf)
		}
	}
}

// writeTextNode 写入文本节点。
func (e *htmlTextExtractor) writeTextNode(node *html.Node) {
	data := node.Data
	if data == "" {
		return
	}

	if e.mode == htmlModePreRaw {
		// 原样保留：换行与空白都是内容。
		e.write(data)
		return
	}

	if strings.TrimSpace(data) == "" {
		// 纯空白：只有内联元素之间的空白才有意义。
		if hasInlineSibling(node) {
			e.write(" ")
		}
		return
	}

	// 首尾空白：相邻内联元素一侧的空白必须保留。
	lead, core, trail := splitEdgeWhitespace(data)
	core = collapseHTMLWhitespace(core)
	if !prevIsInline(node) {
		lead = ""
	}
	if !nextIsInline(node) {
		trail = ""
	}
	e.write(lead + core + trail)
}

// write 追加正文；必要时先补一个块分隔符。
func (e *htmlTextExtractor) write(s string) {
	if s == "" {
		return
	}
	if e.pending && e.buf.Len() > 0 {
		e.buf.WriteString(e.separator)
	}
	e.pending = false
	e.buf.WriteString(s)
}

// breakBlock 标记块级边界：下一个写入前先补分隔符。
func (e *htmlTextExtractor) breakBlock() {
	if e.buf.Len() > 0 {
		e.pending = true
	}
}

// collapseHTMLWhitespace 把连续的空白折叠成单个空格，并去掉首尾空白。
func collapseHTMLWhitespace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// htmlAttrValue 读取元素的属性值；不存在时返回空串。
func htmlAttrValue(node *html.Node, key string) string {
	for _, attr := range node.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}
