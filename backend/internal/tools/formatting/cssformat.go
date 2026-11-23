package formatting

import (
	"bytes"
	"strings"

	"github.com/tdewolff/minify/v2"
	mincss "github.com/tdewolff/minify/v2/css"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

// CSSFormatRequest 是 css-format 工具的请求。
type CSSFormatRequest struct {
	// Input 是待处理的 CSS 文本。
	Input TextInput `json:"input"`
	// Action 是 format、minify 或 validate。
	Action string `json:"action"`
	// Indent 是缩进宽度；默认 2。
	Indent int `json:"indent"`
	// KeepComments 是否保留注释；缺省为 true。
	KeepComments *bool `json:"keepComments"`
}

// CSSFormatResult 是 css-format 工具的响应。
type CSSFormatResult struct {
	// Output 是处理结果；validate 时为空串。
	Output string `json:"output"`
	// Valid 是内容是否合法。
	Valid bool `json:"valid"`
	// Error 是语法错误的位置与原因；合法时为 nil。
	Error *SyntaxError `json:"error,omitempty"`
	// CommentsLost 标记注释是否被丢弃。
	CommentsLost bool `json:"commentsLost,omitempty"`
}

// CSSFormat 美化、压缩或校验 CSS。
//
// **不加载任何外部资源**：`@import` 的目标既不读取也不下载，
// 只当作普通 at-rule 保留。
//
// 值的语义**逐字保留**：声明的值取自原文，
// 因此 `calc(1px + 2px)` 里的空格、函数与字符串都不会被改写。
func CSSFormat(req *CSSFormatRequest) (CSSFormatResult, error) {
	if err := req.Validate(); err != nil {
		return CSSFormatResult{}, err
	}

	text, err := req.Input.Text()
	if err != nil {
		return CSSFormatResult{}, err
	}

	switch action(req.Action) {
	case ActionMinify:
		out, minErr := minifyCSS(text)
		if minErr != nil {
			se := cssSyntaxError(text, minErr)
			return CSSFormatResult{Output: "", Valid: false, Error: &se}, nil
		}
		// 压缩器只保留 `/*!` 重要注释，普通注释一律丢弃。
		return CSSFormatResult{
			Output:       out,
			Valid:        true,
			CommentsLost: hasCSSComment(text) && !hasImportantCSSComment(text),
		}, nil
	case ActionValidate:
		if se := validateCSS(text); se != nil {
			return CSSFormatResult{Output: "", Valid: false, Error: se}, nil
		}
		return CSSFormatResult{Valid: true}, nil
	default:
		out, lost, se := formatCSS(text, indentWidth(req.Indent), req.keepComments())
		if se != nil {
			return CSSFormatResult{Output: "", Valid: false, Error: se}, nil
		}
		return CSSFormatResult{Output: out, Valid: true, CommentsLost: lost}, nil
	}
}

// Validate 做字段级校验。
func (r *CSSFormatRequest) Validate() error {
	if err := validateAction(r.Action); err != nil {
		return err
	}
	if err := validateIndent(r.Indent); err != nil {
		return err
	}
	return r.Input.Validate("input")
}

// keepComments 返回是否保留注释；缺省为 true。
func (r *CSSFormatRequest) keepComments() bool {
	if r.KeepComments == nil {
		return true
	}
	return *r.KeepComments
}

// cssBlock 是 CSS 里的一个 `{ ... }` 块。
type cssBlock struct {
	// offset 是块开始 `{` 在原文中的字节偏移。
	offset int
	// line 是块开始所在的行。
	line int
	// raw 是原文，用于计算列号。
	raw string
}

// formatCSS 美化 CSS。
//
// 做法是**按原文切片重建**：
//
//   - 声明的值与 at-rule 前导都**逐字**取自原文，
//     因此 `calc(1px + 2px)` 里的空格、函数与字符串都原样保留；
//   - 选择器由记号**重新排版**（组合符与逗号两侧加空格），
//     因为解析器会把选择器里的空白丢掉。
//
// 两种做法都**不改变语义**：记号序列与原文一致，只是空白被重排。
func formatCSS(text string, indent int, keepComments bool) (string, bool, *SyntaxError) {
	p := css.NewParser(parse.NewInputString(text), false)

	var buf bytes.Buffer
	pad := indentString(indent)
	depth := 0
	lost := false

	// 未闭合的块按栈记录：CSS 解析器按规范会**恢复**未闭合的块，
	// 不会报错，因此由这里显式判定。
	var open []cssBlock

	for {
		before := p.Offset()
		gt, _, data := p.Next()
		after := p.Offset()

		if gt == css.ErrorGrammar {
			if p.HasParseError() {
				se := cssSyntaxErrorAt(text, after)
				return "", false, &se
			}
			break
		}

		raw := cssRawSlice(text, before, after)

		switch gt {
		case css.CommentGrammar:
			if !keepComments {
				lost = true
				continue
			}
			writeCSSLine(&buf, pad, depth, strings.TrimSpace(string(data)))

		case css.BeginRulesetGrammar:
			writeCSSBlock(&buf, pad, depth, joinCSSSelector(p.Values()))
			open = append(open, cssBlock{
				offset: before,
				line:   cssLineOf(text, before),
				raw:    text,
			})
			depth++

		case css.EndRulesetGrammar:
			if se := cssUnclosedBlock(open, data); se != nil {
				return "", false, se
			}
			if depth > 0 {
				depth--
				open = open[:len(open)-1]
			}
			writeCSSLine(&buf, pad, depth, "}")

		case css.BeginAtRuleGrammar:
			writeCSSBlock(&buf, pad, depth, cssTrimBlock(raw))
			open = append(open, cssBlock{
				offset: before,
				line:   cssLineOf(text, before),
				raw:    text,
			})
			depth++

		case css.EndAtRuleGrammar:
			if se := cssUnclosedBlock(open, data); se != nil {
				return "", false, se
			}
			if depth > 0 {
				depth--
				open = open[:len(open)-1]
			}
			writeCSSLine(&buf, pad, depth, "}")

		case css.DeclarationGrammar:
			writeCSSLine(&buf, pad, depth, cssDeclarationText(raw, string(data)))

		case css.CustomPropertyGrammar:
			// 自定义属性的值是**任意记号序列**，空白可能有意义：
			// 因此逐字保留，只裁掉首尾空白。
			writeCSSLine(&buf, pad, depth, cssDeclarationText(raw, string(data)))

		case css.AtRuleGrammar:
			writeCSSLine(&buf, pad, depth, cssTrimSemicolon(raw))

		default:
			// 未专门处理的语法单元：按原文切片输出，避免丢失内容。
			trimmed := strings.TrimSpace(raw)
			if trimmed == "" {
				continue
			}
			writeCSSLine(&buf, pad, depth, trimmed)
		}
	}

	// 块没有闭合：这是解析器不会报、但确实写错了的情况。
	if len(open) > 0 {
		se := SyntaxError{Message: "unclosed block", Line: open[0].line}
		if col := cssColumnOf(text, open[0].offset); col > 0 {
			se.Column = col
		}
		return "", false, &se
	}

	return strings.TrimRight(buf.String(), "\n"), lost, nil
}

// writeCSSLine 写一行内容：缩进 + 文本 + 换行。
func writeCSSLine(buf *bytes.Buffer, pad string, depth int, line string) {
	if line == "" {
		return
	}
	writeCSSIndent(buf, pad, depth)
	buf.WriteString(line)
	buf.WriteString("\n")
}

// writeCSSBlock 写一个块的开始：缩进 + 前导 + " {"。
func writeCSSBlock(buf *bytes.Buffer, pad string, depth int, prelude string) {
	writeCSSIndent(buf, pad, depth)
	buf.WriteString(prelude)
	buf.WriteString(" {\n")
}

// writeCSSIndent 写缩进。
func writeCSSIndent(buf *bytes.Buffer, pad string, depth int) {
	for i := 0; i < depth; i++ {
		buf.WriteString(pad)
	}
}

// cssRawSlice 取出原文区间。
//
// 区间可能越过输入末尾（解析器在错误处停止），越界时返回空串。
func cssRawSlice(text string, start, end int) string {
	if start < 0 || end > len(text) || start > end {
		return ""
	}
	return text[start:end]
}

// cssTrimBlock 去掉块前导末尾的 `{`。
func cssTrimBlock(raw string) string {
	trimmed := strings.TrimRight(raw, " \t\r\n")
	if !strings.HasSuffix(trimmed, "{") {
		return strings.TrimSpace(trimmed)
	}
	return strings.TrimSpace(strings.TrimSuffix(trimmed, "{"))
}

// cssTrimSemicolon 去掉 at-rule 末尾的 `;`。
func cssTrimSemicolon(raw string) string {
	trimmed := strings.TrimRight(raw, " \t\r\n")
	return strings.TrimSpace(strings.TrimSuffix(trimmed, ";"))
}

// cssDeclarationText 把声明原文排版成 `prop: value;`。
//
// 值**逐字保留**：`calc(1px + 2px)` 的空格、函数与字符串都不动。
func cssDeclarationText(raw, prop string) string {
	body := strings.TrimLeft(raw, " \t\r\n")

	// 声明末尾没有分号时，解析器会多吞一个块的结束符，先把它摘掉。
	if strings.HasSuffix(body, "}") {
		body = strings.TrimRight(body[:len(body)-1], " \t\r\n")
	}
	body = strings.TrimSpace(body)
	body = strings.TrimSuffix(body, ";")

	rest := strings.TrimPrefix(body, prop)
	rest = strings.TrimSpace(rest)
	rest = strings.TrimPrefix(rest, ":")
	rest = strings.TrimSpace(rest)

	return prop + ": " + rest + ";"
}

// joinCSSSelector 把选择器记号排版成可读形式。
//
// 解析器会丢掉选择器里的空白，因此这里按 CSS 惯例补回：
// 逗号与组合符两侧加空格，括号与方括号内侧不加。
func joinCSSSelector(tokens []css.Token) string {
	var buf strings.Builder
	var prev css.Token
	first := true

	for _, tok := range tokens {
		if tok.TokenType == css.WhitespaceToken {
			continue
		}

		if !first && cssSelectorNeedsSpace(prev, tok) {
			buf.WriteString(" ")
		}
		buf.Write(tok.Data)
		prev = tok
		first = false
	}
	return buf.String()
}

// cssSelectorNeedsSpace 判断两个相邻记号之间是否要插空格。
//
// 参数是**记号本身**而不是记号类型：`.` 与 `#` 也是 DelimToken，
// 但它们是类 / ID 前缀而不是组合符，两侧**不能**加空格。
func cssSelectorNeedsSpace(prev, cur css.Token) bool {
	// 逗号前不留、逗号后必留。
	if cur.TokenType == css.CommaToken {
		return false
	}
	if prev.TokenType == css.CommaToken {
		return true
	}
	// 括号、方括号与冒号内侧不留空格。
	switch cur.TokenType {
	case css.RightParenthesisToken, css.RightBracketToken, css.LeftBracketToken,
		css.ColonToken:
		return false
	}
	switch prev.TokenType {
	case css.LeftParenthesisToken, css.LeftBracketToken, css.ColonToken:
		return false
	}
	// 属性选择器里的等号两侧不留空格：`[data-x="y"]`。
	if isCSSAssign(prev) || isCSSAssign(cur) {
		return false
	}
	// 组合符 `>`、`+`、`~` 两侧留空格；`.` 与 `#` 不留。
	prevComb := prev.TokenType == css.DelimToken && isCSSCombinator(prev.Data)
	curComb := cur.TokenType == css.DelimToken && isCSSCombinator(cur.Data)
	if prevComb || curComb {
		return true
	}
	if prev.TokenType == css.DelimToken || cur.TokenType == css.DelimToken {
		return false
	}
	return true
}

// isCSSAssign 判断记号是否是属性选择器里的等号。
func isCSSAssign(tok css.Token) bool {
	return tok.TokenType == css.DelimToken && len(tok.Data) == 1 && tok.Data[0] == '='
}

// isCSSCombinator 判断记号是否是子选择器组合符。
func isCSSCombinator(data []byte) bool {
	if len(data) != 1 {
		return false
	}
	switch data[0] {
	case '>', '+', '~':
		return true
	}
	return false
}

// validateCSS 只校验语法，不产出结果。
func validateCSS(text string) *SyntaxError {
	p := css.NewParser(parse.NewInputString(text), false)

	depth := 0
	var open []cssBlock

	for {
		before := p.Offset()
		gt, _, data := p.Next()

		switch gt {
		case css.ErrorGrammar:
			if p.HasParseError() {
				se := cssSyntaxErrorAt(text, p.Offset())
				return &se
			}
			if len(open) > 0 {
				se := SyntaxError{Message: "unclosed block", Line: open[0].line}
				if col := cssColumnOf(text, open[0].offset); col > 0 {
					se.Column = col
				}
				return &se
			}
			return nil
		case css.BeginRulesetGrammar, css.BeginAtRuleGrammar:
			open = append(open, cssBlock{
				offset: before,
				line:   cssLineOf(text, before),
				raw:    text,
			})
			depth++
		case css.EndRulesetGrammar, css.EndAtRuleGrammar:
			if se := cssUnclosedBlock(open, data); se != nil {
				return se
			}
			if depth > 0 {
				depth--
				open = open[:len(open)-1]
			}
		}
	}
}

// cssUnclosedBlock 判定块是否未闭合。
//
// CSS 解析器按语法规范做**错误恢复**：遇到未闭合的块时，
// 它会自己补一个结束标记（该记号的数据为空）。
// 因此「结束记号的数据为空」就是「原文少了一个 `}`」的信号。
func cssUnclosedBlock(open []cssBlock, data []byte) *SyntaxError {
	if len(open) == 0 || len(data) > 0 {
		return nil
	}
	se := SyntaxError{Message: "unclosed block", Line: open[0].line}
	if col := cssColumnOf(open[0].raw, open[0].offset); col > 0 {
		se.Column = col
	}
	return &se
}

// cssLineOf 返回字节偏移所在的行号。
func cssLineOf(text string, offset int) int {
	line, _ := positionOf(text, offset+1)
	return line
}

// cssColumnOf 返回字节偏移所在的列号。
func cssColumnOf(text string, offset int) int {
	_, column := positionOf(text, offset+1)
	return column
}

// minifyCSS 压缩 CSS。
func minifyCSS(text string) (string, error) {
	m := minify.New()
	var buf bytes.Buffer
	if err := mincss.Minify(m, &buf, strings.NewReader(text), nil); err != nil {
		return "", err
	}
	return strings.TrimRight(buf.String(), "\n"), nil
}

// cssSyntaxError 把压缩错误转成带行列的结构化错误。
func cssSyntaxError(text string, err error) SyntaxError {
	se := SyntaxError{Message: "invalid CSS"}
	if err == nil {
		return se
	}
	msg := err.Error()
	if loc := yamlLineRE.FindStringSubmatch(msg); loc != nil {
		if line, convErr := atoiSafe(loc[1]); convErr == nil {
			se.Line = line
			se.Column = 1
			return se
		}
	}
	return se
}

// cssSyntaxErrorAt 按字节偏移定位 CSS 语法错误。
func cssSyntaxErrorAt(text string, offset int) SyntaxError {
	se := SyntaxError{Message: "invalid CSS"}
	line, column := positionOf(text, offset)
	se.Line = line
	se.Column = column
	return se
}

// hasCSSComment 判断原文是否含 CSS 注释。
func hasCSSComment(text string) bool {
	return strings.Contains(text, "/*")
}

// hasImportantCSSComment 判断原文是否含 `/*!` 重要注释。
func hasImportantCSSComment(text string) bool {
	return strings.Contains(text, "/*!")
}
