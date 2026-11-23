package formatting

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// JSONFormatRequest 是 json-format 工具的请求。
type JSONFormatRequest struct {
	// Input 是待处理的 JSON 文本。
	Input TextInput `json:"input"`
	// Action 是 format、minify、validate 或 query。
	Action string `json:"action"`
	// Path 是 JSONPath 受限子集表达式；仅 query 时使用。
	Path string `json:"path"`
	// Indent 是缩进宽度；默认 2。
	Indent int `json:"indent"`
	// SortKeys 是否按键排序。
	SortKeys bool `json:"sortKeys"`
	// EscapeUnicode 是否转义非 ASCII 字符。
	EscapeUnicode bool `json:"escapeUnicode"`
	// Dialect 是方言；默认 json（JSONC 也支持）。
	Dialect string `json:"dialect"`
}

// JSONFormatResult 是 json-format 工具的响应。
type JSONFormatResult struct {
	// Output 是处理结果；validate 与 query 时为空串。
	Output string `json:"output"`
	// Valid 是内容是否合法。
	Valid bool `json:"valid"`
	// Found 是 query 是否命中节点。
	Found bool `json:"found"`
	// NodeType 是命中节点的 JSON 类型；query 单命中时有效。
	NodeType string `json:"nodeType,omitempty"`
	// Value 是命中节点的原始 JSON 文本；query 单命中时有效。
	Value string `json:"value,omitempty"`
	// Matches 是通配路径命中的全部节点；query 含通配时有效。
	Matches []JSONPathMatch `json:"matches,omitempty"`
	// Error 是语法错误的位置与原因；合法时为 nil。
	Error *SyntaxError `json:"error,omitempty"`
}

// JSONPathMatch 是 query 命中的一个节点。
type JSONPathMatch struct {
	// Path 是规范化路径，可直接粘回查询框。
	Path string `json:"path"`
	// Value 是节点的原始 JSON 文本。
	Value string `json:"value"`
}

// JSONFormat 美化、压缩或校验 JSON。
func JSONFormat(req *JSONFormatRequest) (JSONFormatResult, error) {
	if err := req.Validate(); err != nil {
		return JSONFormatResult{}, err
	}

	text, err := req.Input.Text()
	if err != nil {
		return JSONFormatResult{}, err
	}

	// JSONC 先被转成**等长**的 JSON：注释与尾逗号被抹成空白，
	// 因此键序、重复键检测与错误位置都与标准 JSON 一致。
	if req.dialect() == JSONDialectJSONC {
		stripped, stripErr := stripJSONC(text)
		if stripErr != nil {
			se := SyntaxError{Message: "invalid JSONC"}
			var cause *jsoncError
			if errors.As(stripErr, &cause) && cause.offset > 0 {
				se.Offset = cause.offset
				se.Line, se.Column = positionOf(text, cause.offset)
			}
			return JSONFormatResult{Output: "", Valid: false, Error: &se}, nil
		}
		text = stripped
	}

	value, synErr := parseJSON(text)
	if synErr != nil {
		return JSONFormatResult{
			Output: "",
			Valid:  false,
			Error:  synErr,
		}, nil
	}

	if action(req.Action) == ActionQuery {
		return queryJSON(value, req)
	}

	if action(req.Action) == ActionValidate {
		return JSONFormatResult{Valid: true}, nil
	}

	var out string
	switch action(req.Action) {
	case ActionMinify:
		out, err = minifyJSON(value, req.EscapeUnicode)
	default:
		out, err = formatJSON(value, indentWidth(req.Indent), req.SortKeys, req.EscapeUnicode)
	}
	if err != nil {
		return JSONFormatResult{}, err
	}

	return JSONFormatResult{Output: out, Valid: true}, nil
}

// Validate 做字段级校验。
func (r *JSONFormatRequest) Validate() error {
	if err := validateJSONAction(r.Action); err != nil {
		return err
	}
	if err := validateIndent(r.Indent); err != nil {
		return err
	}
	switch r.Dialect {
	case "", JSONDialectJSON, JSONDialectJSONC:
	default:
		return tools.InvalidField("dialect", JSONDialects(), r.Dialect)
	}
	if action(r.Action) == ActionQuery {
		if _, err := r.pathSteps(); err != nil {
			return err
		}
	}
	return r.Input.Validate("input")
}

// pathSteps 解析并校验路径。
//
// 语法错误统一报 `INVALID_FIELD`（`field="path"`）：`actual` 只放简短的
// 原因标记，**不**回显用户填写的路径。
func (r *JSONFormatRequest) pathSteps() ([]jsonPathStep, error) {
	if strings.TrimSpace(r.Path) == "" {
		return nil, tools.MissingField("path")
	}
	steps, pathErr := parseJSONPath(r.Path)
	if pathErr != nil {
		return nil, tools.InvalidField("path", jsonPathForms(), pathErr.reason)
	}
	return steps, nil
}

// queryJSON 按受限 JSONPath 定位节点。
//
// 通配路径返回全部命中（`matches`），单目标路径返回节点类型与原始文本；
// 未命中时 `found=false`，**不**报错 —— 查不到不是语法错误。
func queryJSON(value any, req *JSONFormatRequest) (JSONFormatResult, error) {
	steps, err := req.pathSteps()
	if err != nil {
		return JSONFormatResult{}, err
	}

	matches := evalJSONPath(value, steps)
	out := JSONFormatResult{Valid: true}
	if len(matches) == 0 {
		return out, nil
	}

	out.Found = true
	if jsonPathHasWildcard(steps) {
		out.Matches = make([]JSONPathMatch, 0, len(matches))
		for _, match := range matches {
			out.Matches = append(out.Matches, JSONPathMatch{
				Path:  match.path,
				Value: jsonValueText(match.value),
			})
		}
		return out, nil
	}

	out.NodeType = jsonNodeType(matches[0].value)
	out.Value = jsonValueText(matches[0].value)
	return out, nil
}

// jsonValueText 把节点渲染成压缩的 JSON 文本。
func jsonValueText(value any) string {
	var buf bytes.Buffer
	if err := writeFormattedJSON(&buf, value, 0, false, 0, false); err != nil {
		return ""
	}
	return buf.String()
}

// dialect 返回方言；缺省为 json。
func (r *JSONFormatRequest) dialect() string {
	if r.Dialect == "" {
		return JSONDialectJSON
	}
	return r.Dialect
}

// jsonMember 是 JSON 对象的一个成员（**有序**）。
type jsonMember struct {
	// Key 是键名。
	Key string
	// Value 是值。
	Value any
}

// jsonObject 是保序的 JSON 对象。
type jsonObject struct {
	// members 是成员列表，按原文顺序。
	members []jsonMember
	// index 是键到成员的索引，用于查重。
	index map[string]int
}

// jsonArray 是 JSON 数组。
type jsonArray struct {
	// items 是元素列表。
	items []any
}

// parseJSON 解析 JSON，同时检测重复键。
//
// 标准库**允许**重复键（后者覆盖前者），但对工具使用者来说
// 重复键几乎总是拼写错误，因此显式检出并报错。
//
// 解析走 `json.Decoder.Token()` 流式接口而不是 `Unmarshal`：
// 后者把对象解成 `map[string]any`，**键序会被打乱**，
// 而键序是用户数据，格式化工具不能把它弄丢。
func parseJSON(text string) (any, *SyntaxError) {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()

	value, err := decodeJSONValue(dec, text)
	if err != nil {
		se := jsonSyntaxError(text, err)
		return nil, &se
	}

	// 拒绝尾随内容：请求体只允许一个 JSON 值。
	// 位置取**第一个非空白字符**，而不是解码器读到的位置。
	trailingOffset := firstNonSpace(text, int(dec.InputOffset()))
	if _, err := dec.Token(); err != io.EOF {
		se := SyntaxError{Message: "trailing content"}
		if trailingOffset < len(text) {
			se.Offset = trailingOffset + 1
			se.Line, se.Column = positionOf(text, se.Offset)
		}
		return nil, &se
	}

	return value, nil
}

// firstNonSpace 返回从 from 起的第一个非空白字节下标；没有则返回 len(text)。
func firstNonSpace(text string, from int) int {
	for i := from; i < len(text); i++ {
		switch text[i] {
		case ' ', '\t', '\r', '\n':
			continue
		default:
			return i
		}
	}
	return len(text)
}

// decodeJSONValue 递归解析 JSON 值，并检查对象内的重复键。
func decodeJSONValue(dec *json.Decoder, source string) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}

	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			return decodeJSONObject(dec, source)
		case '[':
			return decodeJSONArray(dec, source)
		default:
			return nil, fmt.Errorf("unexpected delimiter")
		}
	default:
		return tok, nil
	}
}

// decodeJSONObject 解析 JSON 对象，保持键序。
func decodeJSONObject(dec *json.Decoder, source string) (*jsonObject, error) {
	out := &jsonObject{index: make(map[string]int, 8)}

	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, ok := keyTok.(string)
		if !ok {
			return nil, fmt.Errorf("object key is not a string")
		}
		if _, dup := out.index[key]; dup {
			// InputOffset 在读完键之后，指向闭合引号之后；
			// 向前找回键的起始引号，报错位置才对得上原文。
			end := int(dec.InputOffset())
			start := stringTokenStart(source, end)
			offset := 0
			if start >= 0 {
				offset = start + 1
			}
			return nil, &duplicateKeyError{key: key, offset: offset}
		}

		value, err := decodeJSONValue(dec, source)
		if err != nil {
			return nil, err
		}
		out.index[key] = len(out.members)
		out.members = append(out.members, jsonMember{Key: key, Value: value})
	}

	// 消费对象结束符。
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	return out, nil
}

// decodeJSONArray 解析 JSON 数组。
func decodeJSONArray(dec *json.Decoder, source string) (*jsonArray, error) {
	out := &jsonArray{}

	for dec.More() {
		value, err := decodeJSONValue(dec, source)
		if err != nil {
			return nil, err
		}
		out.items = append(out.items, value)
	}

	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	return out, nil
}

// formatJSON 美化 JSON。
func formatJSON(value any, indent int, sortKeys bool, escapeUnicode bool) (string, error) {
	var buf bytes.Buffer
	if err := writeFormattedJSON(&buf, value, indent, escapeUnicode, 0, sortKeys); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// minifyJSON 压缩 JSON。
func minifyJSON(value any, escapeUnicode bool) (string, error) {
	var buf bytes.Buffer
	if err := writeFormattedJSON(&buf, value, 0, escapeUnicode, 0, false); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// writeFormattedJSON 把值写入缓冲区。
//
// sortKeys 为真时对象按键排序；否则保持原文顺序。
func writeFormattedJSON(buf *bytes.Buffer, value any, indent int, escapeUnicode bool, depth int, sortKeys bool) error {
	pad := indentString(indent)
	inner := strings.Repeat(pad, depth+1)
	outer := strings.Repeat(pad, depth)

	switch v := value.(type) {
	case *jsonObject:
		if len(v.members) == 0 {
			buf.WriteString("{}")
			return nil
		}
		members := v.members
		if sortKeys {
			members = sortedMembers(members)
		}

		buf.WriteString("{")
		if indent > 0 {
			buf.WriteString("\n")
		}
		for i, m := range members {
			buf.WriteString(inner)
			buf.WriteString(jsonString(m.Key, escapeUnicode))
			buf.WriteString(":")
			if indent > 0 {
				buf.WriteString(" ")
			}
			if err := writeFormattedJSON(buf, m.Value, indent, escapeUnicode, depth+1, sortKeys); err != nil {
				return err
			}
			if i < len(members)-1 {
				buf.WriteString(",")
			}
			if indent > 0 {
				buf.WriteString("\n")
			}
		}
		buf.WriteString(outer)
		buf.WriteString("}")

	case *jsonArray:
		if len(v.items) == 0 {
			buf.WriteString("[]")
			return nil
		}
		buf.WriteString("[")
		if indent > 0 {
			buf.WriteString("\n")
		}
		for i, item := range v.items {
			buf.WriteString(inner)
			if err := writeFormattedJSON(buf, item, indent, escapeUnicode, depth+1, sortKeys); err != nil {
				return err
			}
			if i < len(v.items)-1 {
				buf.WriteString(",")
			}
			if indent > 0 {
				buf.WriteString("\n")
			}
		}
		buf.WriteString(outer)
		buf.WriteString("]")

	default:
		encoded, err := marshalScalar(value, escapeUnicode)
		if err != nil {
			return err
		}
		buf.WriteString(encoded)
	}
	return nil
}

// sortedMembers 返回按键排序的成员副本（原切片不变）。
func sortedMembers(members []jsonMember) []jsonMember {
	out := make([]jsonMember, len(members))
	copy(out, members)

	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Key < out[j-1].Key; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// marshalScalar 编码标量值。
func marshalScalar(value any, escapeUnicode bool) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(!escapeUnicode)
	if err := enc.Encode(value); err != nil {
		return "", err
	}
	return strings.TrimRight(buf.String(), "\n"), nil
}

// jsonString 把字符串编码为 JSON 字面量。
func jsonString(s string, escapeUnicode bool) string {
	encoded, err := marshalScalar(s, escapeUnicode)
	if err != nil {
		return `""`
	}
	return encoded
}

// jsonSyntaxError 把 JSON 解析错误转成带行列的结构化错误。
func jsonSyntaxError(source string, err error) SyntaxError {
	se := SyntaxError{Message: "invalid JSON"}

	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		se.Offset = int(syntaxErr.Offset)
		se.Line, se.Column = positionOf(source, se.Offset)
		return se
	}

	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		if typeErr.Offset > 0 {
			se.Offset = int(typeErr.Offset)
			se.Line, se.Column = positionOf(source, se.Offset)
		}
		se.Message = "invalid JSON value type"
		return se
	}

	// 重复键：位置取**该键**的起始引号，消息里带字段名但**不含**输入内容。
	var dupErr *duplicateKeyError
	if errors.As(err, &dupErr) {
		se.Message = "duplicate object key"
		if dupErr.offset > 0 {
			se.Offset = dupErr.offset
			se.Line, se.Column = positionOf(source, se.Offset)
		}
		return se
	}

	return se
}

// duplicateKeyError 是重复键错误，携带键的起始偏移。
type duplicateKeyError struct {
	// key 是重复的键名。
	key string
	// offset 是键的起始位置，从 1 开始；无法定位时为 0。
	offset int
}

// Error 返回错误描述。
func (e *duplicateKeyError) Error() string {
	return "duplicate key " + strconv.Quote(e.key)
}

// stringTokenStart 从字符串字面量的结束位置向前找回起始引号。
//
// end 是闭合引号之后的下标（解码器 InputOffset 的口径）。
// 找不到时返回 -1。
func stringTokenStart(source string, end int) int {
	for i := end - 2; i >= 0; i-- {
		if source[i] != '"' {
			continue
		}
		// 前导反斜杠为偶数个时，这个引号才是字符串的起点。
		slashes := 0
		for j := i - 1; j >= 0 && source[j] == '\\'; j-- {
			slashes++
		}
		if slashes%2 == 0 {
			return i
		}
	}
	return -1
}
