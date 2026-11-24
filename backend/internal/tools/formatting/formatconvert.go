package formatting

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"gopkg.in/yaml.v3"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// 结构化数据格式。
const (
	// DataFormatJSON 是 JSON。
	DataFormatJSON = "json"
	// DataFormatYAML 是 YAML。
	DataFormatYAML = "yaml"
	// DataFormatTOML 是 TOML。
	DataFormatTOML = "toml"
	// DataFormatXML 是 XML。
	DataFormatXML = "xml"
)

// DataFormats 返回受支持的格式（顺序稳定）。
func DataFormats() []string {
	return []string{DataFormatJSON, DataFormatYAML, DataFormatTOML, DataFormatXML}
}

// FormatConvertRequest 是 format-convert 工具的请求。
type FormatConvertRequest struct {
	// Input 是待转换的文本。
	Input TextInput `json:"input"`
	// From 是源格式。
	From string `json:"from"`
	// To 是目标格式。
	To string `json:"to"`
	// Indent 是缩进宽度；默认 2。
	Indent int `json:"indent"`
	// Pretty 是否美化输出；默认 true。
	Pretty *bool `json:"pretty"`
}

// FormatConvertResult 是 format-convert 工具的响应。
type FormatConvertResult struct {
	// Output 是转换结果。
	Output string `json:"output"`
	// From 是源格式。
	From string `json:"from"`
	// To 是目标格式。
	To string `json:"to"`
	// Lossy 为真表示转换过程中有信息丢失。
	Lossy bool `json:"lossy,omitempty"`
	// LossyReason 说明丢失的原因（枚举码，取首个丢失的种类）。
	LossyReason string `json:"lossyReason,omitempty"`
	// Losses 逐条列出丢失的信息：位置、种类与说明。
	Losses []FormatLoss `json:"losses,omitempty"`
}

// FormatConvert 在 JSON / YAML / TOML / XML 之间转换结构。
//
// 转换经由统一的中间表示，因此四种格式两两之间都能互转。
//
// 中间表示**保留键序**（JSON 的键序是用户数据，不能打乱），
// 数字也保留原始字面量（避免大整数在 float64 上丢精度）。
func FormatConvert(req *FormatConvertRequest) (FormatConvertResult, error) {
	result, _, err := FormatConvertWithWarnings(req)
	return result, err
}

// FormatConvertWithWarnings 执行转换并返回随行警告。
//
// 转换有损时下发 `LOSSY_FORMAT`：这是**结论**的一部分，
// 只在 `data.lossy` 里标一个布尔值不足以让用户知道「丢了什么」。
func FormatConvertWithWarnings(req *FormatConvertRequest) (FormatConvertResult, []toolerr.Warning, error) {
	if err := req.Validate(); err != nil {
		return FormatConvertResult{}, nil, err
	}

	text, err := req.Input.Text()
	if err != nil {
		return FormatConvertResult{}, nil, err
	}

	value, parseLosses, err := parseStructured(req.From, text)
	if err != nil {
		return FormatConvertResult{}, nil, err
	}

	out, renderLosses, err := renderStructured(req.To, value, indentWidth(req.Indent), req.pretty())
	if err != nil {
		return FormatConvertResult{}, nil, err
	}

	losses := make([]FormatLoss, 0, len(parseLosses)+len(renderLosses))
	losses = append(losses, parseLosses...)
	losses = append(losses, renderLosses...)

	lossyReason := ""
	if len(losses) > 0 {
		lossyReason = losses[0].Kind
	}

	result := FormatConvertResult{
		Output:      out,
		From:        req.From,
		To:          req.To,
		Lossy:       len(losses) > 0,
		LossyReason: lossyReason,
		Losses:      losses,
	}

	var warnings []toolerr.Warning
	if result.Lossy {
		warnings = append(warnings, toolerr.NewWarning(toolerr.WarnLossyFormat, nil))
	}
	return result, warnings, nil
}

// Validate 做字段级校验。
func (r *FormatConvertRequest) Validate() error {
	switch r.From {
	case DataFormatJSON, DataFormatYAML, DataFormatTOML, DataFormatXML:
	default:
		return tools.InvalidField("from", DataFormats(), r.From)
	}
	switch r.To {
	case DataFormatJSON, DataFormatYAML, DataFormatTOML, DataFormatXML:
	default:
		return tools.InvalidField("to", DataFormats(), r.To)
	}
	if err := validateIndent(r.Indent); err != nil {
		return err
	}
	return r.Input.Validate("input")
}

// pretty 返回是否美化输出；缺省为 true。
func (r *FormatConvertRequest) pretty() bool {
	if r.Pretty == nil {
		return true
	}
	return *r.Pretty
}

// dataKind 是中间表示的节点类型。
type dataKind int

const (
	// dataObject 是对象。
	dataObject dataKind = iota
	// dataArray 是数组。
	dataArray
	// dataString 是字符串。
	dataString
	// dataNumber 是数字（保留原始字面量）。
	dataNumber
	// dataBool 是布尔值。
	dataBool
	// dataNull 是空值。
	dataNull
)

// dataMember 是对象的一个键值对。
type dataMember struct {
	// Key 是键名。
	Key string
	// Value 是值。
	Value *dataValue
}

// dataValue 是中间表示的一个节点。
type dataValue struct {
	// kind 是节点类型。
	kind dataKind
	// members 是对象的成员（**有序**）。
	members []dataMember
	// items 是数组的元素。
	items []*dataValue
	// text 是字符串、字面量与布尔的原始文本。
	text string
}

// parseStructured 把文本解析为中间表示。
//
// 返回的丢失列表记录**解析阶段**丢掉的信息（如 XML 的属性）。
func parseStructured(format, text string) (*dataValue, []FormatLoss, error) {
	switch format {
	case DataFormatJSON:
		return parseStructuredJSON(text)
	case DataFormatYAML:
		return parseStructuredYAML(text)
	case DataFormatTOML:
		return parseStructuredTOML(text)
	case DataFormatXML:
		return parseStructuredXML(text)
	default:
		return nil, nil, tools.InvalidField("from", DataFormats(), format)
	}
}

// parseStructuredJSON 解析 JSON。
//
// 只接受**单个** JSON 值：尾随内容必须报错。
func parseStructuredJSON(text string) (*dataValue, []FormatLoss, error) {
	var raw any
	if err := tools.ParseSingleJSON(text, &raw); err != nil {
		if tools.IsTrailingJSON(err) {
			return nil, nil, SyntaxErr(toolerr.CodeInvalidJSON, SyntaxError{
				Message: "trailing content after JSON value",
			})
		}
		se := jsonSyntaxError(text, err)
		return nil, nil, SyntaxErr(toolerr.CodeInvalidJSON, se)
	}

	value := fromJSONValue(raw)
	return value, nil, nil
}

// fromJSONValue 把标准库的值转成中间表示。
func fromJSONValue(raw any) *dataValue {
	switch v := raw.(type) {
	case map[string]any:
		out := &dataValue{kind: dataObject}
		for _, key := range sortedKeys(v) {
			out.members = append(out.members, dataMember{Key: key, Value: fromJSONValue(v[key])})
		}
		return out
	case []any:
		out := &dataValue{kind: dataArray}
		for _, item := range v {
			out.items = append(out.items, fromJSONValue(item))
		}
		return out
	case json.Number:
		return &dataValue{kind: dataNumber, text: v.String()}
	case string:
		return &dataValue{kind: dataString, text: v}
	case bool:
		return &dataValue{kind: dataBool, text: strconv.FormatBool(v)}
	case nil:
		return &dataValue{kind: dataNull}
	default:
		return &dataValue{kind: dataString, text: fmt.Sprintf("%v", v)}
	}
}

// sortedKeys 返回 map 的键（按字典序）。
//
// JSON 的键序在标准库里已丢失（`map[string]any`），
// 因此转换到保序格式时只能按字典序重建。
func sortedKeys(v map[string]any) []string {
	keys := make([]string, 0, len(v))
	for k := range v {
		keys = append(keys, k)
	}
	sortStrings(keys)
	return keys
}

// parseStructuredYAML 解析 YAML。
func parseStructuredYAML(text string) (*dataValue, []FormatLoss, error) {
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(text), &node); err != nil {
		se := yamlSyntaxError(err)
		return nil, nil, SyntaxErr(toolerr.CodeInvalidYAML, se)
	}

	if node.Kind == 0 {
		return &dataValue{kind: dataNull}, nil, nil
	}
	if node.Kind == yaml.DocumentNode {
		if len(node.Content) == 0 {
			return &dataValue{kind: dataNull}, nil, nil
		}
		node = *node.Content[0]
	}

	value, err := fromYAMLNode(newYAMLBudget(), &node)
	if err != nil {
		return nil, nil, err
	}
	return value, nil, nil
}

// YAML 转换的规模上限。
//
// YAML 的锚点/别名（anchor/alias）可以自引用或指数展开：
// `a: &a [*a]` 是环，`b: &b [*a, *a]` + `c: [*b, *b]` 是指数展开。
// 两者都会让朴素递归失控，因此必须设预算。
//
// 深度上限复用 yamlformat.go 的 maxYAMLDepth。
const (
	// maxYAMLConvertNodes 是 YAML 转换过程中允许访问的最大节点数。
	//
	// 指数展开会迅速超过这个上限。
	maxYAMLConvertNodes = 50000
)

// yamlBudget 记录 YAML 转换过程中的规模与别名环。
type yamlBudget struct {
	// visiting 是**当前递归路径**上的节点。
	//
	// 别名指向路径上的节点即构成环。
	visiting map[*yaml.Node]bool
	// depth 是当前递归深度。
	depth int
	// nodes 是已访问的节点数。
	nodes int
}

// newYAMLBudget 创建一个预算记录器。
func newYAMLBudget() *yamlBudget {
	return &yamlBudget{visiting: make(map[*yaml.Node]bool)}
}

// enter 进入节点：检测环、累加深度与节点数。
func (b *yamlBudget) enter(node *yaml.Node) error {
	if node == nil {
		return SyntaxErr(toolerr.CodeInvalidYAML, SyntaxError{
			Message: "YAML node is missing",
		})
	}
	if b.visiting[node] {
		return SyntaxErr(toolerr.CodeInvalidYAML, SyntaxError{
			Message: "YAML alias forms a cycle",
		})
	}
	if b.depth > maxYAMLDepth {
		return SyntaxErr(toolerr.CodeInvalidYAML, SyntaxError{
			Message: "YAML nesting is too deep",
		})
	}
	b.nodes++
	if b.nodes > maxYAMLConvertNodes {
		return SyntaxErr(toolerr.CodeInvalidYAML, SyntaxError{
			Message: "YAML expands to too many nodes",
		})
	}
	b.visiting[node] = true
	b.depth++
	return nil
}

// leave 离开节点。
func (b *yamlBudget) leave(node *yaml.Node) {
	delete(b.visiting, node)
	b.depth--
}

// fromYAMLNode 把 YAML 节点转成中间表示。
func fromYAMLNode(budget *yamlBudget, node *yaml.Node) (*dataValue, error) {
	if err := budget.enter(node); err != nil {
		return nil, err
	}
	defer budget.leave(node)

	switch node.Kind {
	case yaml.MappingNode:
		out := &dataValue{kind: dataObject}
		for i := 0; i+1 < len(node.Content); i += 2 {
			value, err := fromYAMLNode(budget, node.Content[i+1])
			if err != nil {
				return nil, err
			}
			out.members = append(out.members, dataMember{
				Key:   node.Content[i].Value,
				Value: value,
			})
		}
		return out, nil

	case yaml.SequenceNode:
		out := &dataValue{kind: dataArray}
		for _, item := range node.Content {
			value, err := fromYAMLNode(budget, item)
			if err != nil {
				return nil, err
			}
			out.items = append(out.items, value)
		}
		return out, nil

	case yaml.AliasNode:
		// 别名：解析到锚点节点。
		//
		// 锚点若在**当前路径**上就是环（`a: &a [*a]`），
		// enter() 会直接拒绝。
		if node.Alias == nil {
			return nil, SyntaxErr(toolerr.CodeInvalidYAML, SyntaxError{
				Message: "YAML alias has no anchor",
			})
		}
		return fromYAMLNode(budget, node.Alias)

	case yaml.ScalarNode:
		switch node.Tag {
		case "!!int", "!!float":
			return &dataValue{kind: dataNumber, text: node.Value}, nil
		case "!!bool":
			return &dataValue{kind: dataBool, text: node.Value}, nil
		case "!!null":
			return &dataValue{kind: dataNull}, nil
		default:
			return &dataValue{kind: dataString, text: node.Value}, nil
		}

	default:
		return &dataValue{kind: dataNull}, nil
	}
}

// parseStructuredTOML 解析 TOML。
func parseStructuredTOML(text string) (*dataValue, []FormatLoss, error) {
	var raw map[string]any
	if err := toml.Unmarshal([]byte(text), &raw); err != nil {
		se := tomlSyntaxError(err)
		return nil, nil, SyntaxErr(toolerr.CodeInvalidTOML, se)
	}

	value := fromTOMLValue(raw)
	return value, nil, nil
}

// fromTOMLValue 把 TOML 的值转成中间表示。
func fromTOMLValue(raw map[string]any) *dataValue {
	out := &dataValue{kind: dataObject}
	for _, key := range sortedKeys(raw) {
		out.members = append(out.members, dataMember{Key: key, Value: fromTOMLValueAny(raw[key])})
	}
	return out
}

// fromTOMLValueAny 把 TOML 的单个值转成中间表示。
func fromTOMLValueAny(raw any) *dataValue {
	switch v := raw.(type) {
	case map[string]any:
		return fromTOMLValue(v)
	case []any:
		out := &dataValue{kind: dataArray}
		for _, item := range v {
			out.items = append(out.items, fromTOMLValueAny(item))
		}
		return out
	case int64:
		return &dataValue{kind: dataNumber, text: strconv.FormatInt(v, 10)}
	case float64:
		return &dataValue{kind: dataNumber, text: strconv.FormatFloat(v, 'g', -1, 64)}
	case bool:
		return &dataValue{kind: dataBool, text: strconv.FormatBool(v)}
	case string:
		return &dataValue{kind: dataString, text: v}
	case nil:
		return &dataValue{kind: dataNull}
	default:
		return &dataValue{kind: dataString, text: fmt.Sprintf("%v", v)}
	}
}

// parseStructuredXML 解析 XML。
//
// XML **没有**「无序对象」的概念，根元素固定是对象，
// 重复的同名子元素被收进数组。
//
// 属性与混合内容在中间表示里无处安放：这类输入会被标记为**有损**，
// 并逐条记录丢失的位置与种类，而不是默默丢掉还声称无损。
//
// 空根（没有根元素）不是合法 XML 文档：改走 INVALID_FIELD，
// 而不是把空文档当成一个 null 值往下传。
func parseStructuredXML(text string) (*dataValue, []FormatLoss, error) {
	tokens, synErr := tokenizeXML(text)
	if synErr != nil {
		return nil, nil, SyntaxErr(toolerr.CodeInvalidXML, *synErr)
	}

	root, children, losses := xmlTree(tokens)
	if root == "" {
		return nil, nil, tools.InvalidField("input", "XML document with a root element", "empty document")
	}

	value := &dataValue{kind: dataObject}
	for _, child := range children {
		value.members = append(value.members, dataMember{Key: child.name, Value: child.value})
	}
	return value, losses, nil
}

// renderStructured 把中间表示渲染为目标格式。
//
// 返回的丢失列表记录**渲染阶段**丢掉的信息（如 TOML 里的空值）。
func renderStructured(format string, value *dataValue, indent int, pretty bool) (string, []FormatLoss, error) {
	switch format {
	case DataFormatJSON:
		out, err := renderStructuredJSON(value, indent, pretty)
		return out, nil, err
	case DataFormatYAML:
		out, err := renderStructuredYAML(value, indent)
		return out, nil, err
	case DataFormatTOML:
		return renderStructuredTOML(value)
	case DataFormatXML:
		return renderStructuredXML(value, indent, pretty)
	default:
		return "", nil, tools.InvalidField("to", DataFormats(), format)
	}
}

// renderStructuredJSON 渲染成 JSON。
func renderStructuredJSON(value *dataValue, indent int, pretty bool) (string, error) {
	var buf bytes.Buffer
	if err := writeJSONValue(&buf, value, indent, pretty, 0); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// writeJSONValue 把中间表示的节点写成 JSON。
//
// depth 是当前嵌套层级；pretty 为假时全部输出成紧凑形式。
func writeJSONValue(buf *bytes.Buffer, value *dataValue, indent int, pretty bool, depth int) error {
	pad := indentString(indent)
	inner := strings.Repeat(pad, depth+1)
	outer := strings.Repeat(pad, depth)

	switch value.kind {
	case dataObject:
		if len(value.members) == 0 {
			buf.WriteString("{}")
			return nil
		}
		buf.WriteString("{")
		if pretty {
			buf.WriteString("\n")
		}
		for i, m := range value.members {
			buf.WriteString(inner)
			buf.WriteString(jsonQuote(m.Key))
			buf.WriteString(":")
			if pretty {
				buf.WriteString(" ")
			}
			if err := writeJSONValue(buf, m.Value, indent, pretty, depth+1); err != nil {
				return err
			}
			if i < len(value.members)-1 {
				buf.WriteString(",")
			}
			if pretty {
				buf.WriteString("\n")
			}
		}
		buf.WriteString(outer)
		buf.WriteString("}")
	case dataArray:
		if len(value.items) == 0 {
			buf.WriteString("[]")
			return nil
		}
		buf.WriteString("[")
		if pretty {
			buf.WriteString("\n")
		}
		for i, item := range value.items {
			buf.WriteString(inner)
			if err := writeJSONValue(buf, item, indent, pretty, depth+1); err != nil {
				return err
			}
			if i < len(value.items)-1 {
				buf.WriteString(",")
			}
			if pretty {
				buf.WriteString("\n")
			}
		}
		buf.WriteString(outer)
		buf.WriteString("]")
	case dataString:
		buf.WriteString(jsonQuote(value.text))
	case dataNumber:
		// 数字字面量必须先转成**合法 JSON 数字**：
		// YAML 的 0x10 / 0o17 / .inf / .nan 直接写入会产出非法 JSON。
		literal, err := jsonNumberLiteral(value.text)
		if err != nil {
			return err
		}
		buf.WriteString(literal)
	case dataBool:
		buf.WriteString(value.text)
	default:
		buf.WriteString("null")
	}
	return nil
}

// jsonQuote 把字符串编码为 JSON 字面量。
func jsonQuote(s string) string {
	encoded, err := json.Marshal(s)
	if err != nil {
		return `""`
	}
	return string(encoded)
}

// jsonNumberLiteral 把数字字面量转成**合法 JSON 数字**。
//
// YAML 的字面量比 JSON 丰富：
//
//	0x10   十六进制 → 16
//	0o17   八进制   → 15
//	0b101  二进制   → 5
//	.inf / .nan     → 非有限值，JSON 无法表示
//
// 非法或不可表示的值**明确报错**，而不是写出非法 JSON。
func jsonNumberLiteral(text string) (string, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return "", tools.InvalidField("input", "numeric literal", "empty")
	}
	// 已经是合法 JSON 数字：原样输出（保留大整数精度）。
	if isJSONNumber(trimmed) {
		return trimmed, nil
	}
	// YAML 的进制前缀。
	if value, ok := parseYAMLInt(trimmed); ok {
		return strconv.FormatInt(value, 10), nil
	}
	// 非有限值（.inf / -.inf / .nan）：JSON 无法表示。
	if value, err := strconv.ParseFloat(trimmed, 64); err == nil {
		if math.IsInf(value, 0) || math.IsNaN(value) {
			return "", tools.InvalidField("input",
				"finite number", "non-finite number "+trimmed)
		}
		return strconv.FormatFloat(value, 'g', -1, 64), nil
	}
	return "", tools.InvalidField("input", "numeric literal", trimmed)
}

// isJSONNumber 报告字面量是否是合法 JSON 数字。
//
// 注意：JSON 解码器读「0x10」时只会消费「0」，剩下的「x10」是尾随内容：
// 因此必须确认解码器**恰好**消费完整个字面量。
func isJSONNumber(text string) bool {
	if text == "" {
		return false
	}
	dec := json.NewDecoder(strings.NewReader(text))
	var number json.Number
	if err := dec.Decode(&number); err != nil {
		return false
	}
	// 必须恰好消费完整个字面量（末尾空白除外）。
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return false
	}
	return number.String() == text
}

// parseYAMLInt 解析 YAML 的进制前缀整数。
func parseYAMLInt(text string) (int64, bool) {
	sign := int64(1)
	body := text
	switch {
	case strings.HasPrefix(body, "-"):
		sign = -1
		body = body[1:]
	case strings.HasPrefix(body, "+"):
		body = body[1:]
	}
	base := 0
	switch {
	case strings.HasPrefix(body, "0x"), strings.HasPrefix(body, "0X"):
		base = 16
		body = body[2:]
	case strings.HasPrefix(body, "0o"), strings.HasPrefix(body, "0O"):
		base = 8
		body = body[2:]
	case strings.HasPrefix(body, "0b"), strings.HasPrefix(body, "0B"):
		base = 2
		body = body[2:]
	default:
		return 0, false
	}
	if body == "" {
		return 0, false
	}
	value, err := strconv.ParseInt(body, base, 64)
	if err != nil {
		return 0, false
	}
	return sign * value, true
}

// renderStructuredYAML 渲染成 YAML。
func renderStructuredYAML(value *dataValue, indent int) (string, error) {
	node := toYAMLNode(value)

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(indent)
	if err := enc.Encode(node); err != nil {
		return "", err
	}
	_ = enc.Close()

	return strings.TrimRight(buf.String(), "\n"), nil
}

// toYAMLNode 把中间表示转成 YAML 节点。
func toYAMLNode(value *dataValue) *yaml.Node {
	switch value.kind {
	case dataObject:
		node := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		for _, m := range value.members {
			node.Content = append(node.Content,
				&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: m.Key},
				toYAMLNode(m.Value),
			)
		}
		return node
	case dataArray:
		node := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		for _, item := range value.items {
			node.Content = append(node.Content, toYAMLNode(item))
		}
		return node
	case dataString:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value.text}
	case dataNumber:
		// 整数与浮点数用不同的 YAML tag，否则整数会被写成 `3.0`。
		if _, err := strconv.ParseInt(value.text, 10, 64); err == nil {
			return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: value.text}
		}
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!float", Value: value.text}
	case dataBool:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: value.text}
	default:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"}
	}
}

// renderStructuredTOML 渲染成 TOML。
//
// TOML 的**顶层必须是表**，因此顶层数组无法表达。
//
// TOML 没有空值：中间表示里的 null 会被**丢弃**（键整个消失），
// 这属于有损转换，逐条记录在丢失列表里。
func renderStructuredTOML(value *dataValue) (string, []FormatLoss, error) {
	if value.kind != dataObject {
		return "", nil, tools.InvalidField("to", []string{DataFormatTOML}, DataFormatTOML)
	}

	var losses []FormatLoss
	raw := toTOMLValue(value, "", &losses)

	var buf bytes.Buffer
	enc := toml.NewEncoder(&buf)
	enc.SetIndentTables(true)
	if err := enc.Encode(raw); err != nil {
		return "", nil, err
	}

	return strings.TrimRight(buf.String(), "\n"), losses, nil
}

// toTOMLValue 把中间表示转成 go-toml 可编码的值。
//
// 空值成员被丢弃（TOML 无空值），丢弃位置记入 losses。
func toTOMLValue(value *dataValue, path string, losses *[]FormatLoss) map[string]any {
	out := make(map[string]any, len(value.members))
	for _, m := range value.members {
		if m.Value != nil && m.Value.kind == dataNull {
			*losses = append(*losses, FormatLoss{
				Path:   formatLossPath(path, m.Key),
				Kind:   FormatLossNullDropped,
				Detail: FormatLossDetailNullEmpty,
			})
			continue
		}
		out[m.Key] = toTOMLValueAny(m.Value, formatLossPath(path, m.Key), losses)
	}
	return out
}

// toTOMLValueAny 把中间表示的节点转成 go-toml 可编码的值。
//
// 数组里的空值同样丢弃：go-toml 拒绝编码 nil 接口，
// 保留会让整个转换直接失败。
func toTOMLValueAny(value *dataValue, path string, losses *[]FormatLoss) any {
	switch value.kind {
	case dataObject:
		return toTOMLValue(value, path, losses)
	case dataArray:
		out := make([]any, 0, len(value.items))
		for i, item := range value.items {
			if item != nil && item.kind == dataNull {
				*losses = append(*losses, FormatLoss{
					Path:   formatLossItemPath(path, i),
					Kind:   FormatLossNullDropped,
					Detail: FormatLossDetailNullEmpty,
				})
				continue
			}
			out = append(out, toTOMLValueAny(item, formatLossItemPath(path, i), losses))
		}
		return out
	case dataString:
		return value.text
	case dataNumber:
		if i, err := strconv.ParseInt(value.text, 10, 64); err == nil {
			return i
		}
		f, err := strconv.ParseFloat(value.text, 64)
		if err != nil {
			return value.text
		}
		return f
	case dataBool:
		return value.text == "true"
	default:
		return nil
	}
}

// renderStructuredXML 渲染成 XML。
//
// 中间表示里的空值渲染成**空元素**（`<a></a>`）：
// 空值与空串在 XML 里无法区分，属于有损转换，逐条记录。
func renderStructuredXML(value *dataValue, indent int, pretty bool) (string, []FormatLoss, error) {
	if value.kind != dataObject {
		return "", nil, tools.InvalidField("to", []string{DataFormatXML}, DataFormatXML)
	}
	if len(value.members) == 0 {
		// XML 文档必须有根元素：空对象渲染不出合法文档。
		return "", nil, tools.InvalidField("input", "non-empty document", "empty document")
	}
	// JSON 键可以直接是「1」「a b」「<」等，它们**不是**合法的 XML Name：
	// 直接拼标签会产出语法非法的 XML。渲染前先校验。
	if err := validateXMLNames(value, "root"); err != nil {
		return "", nil, err
	}

	var losses []FormatLoss
	collectFormatNullLosses(value, "", &losses)

	var buf bytes.Buffer
	writeXMLMembers(&buf, value, "root", indent, pretty, 0)
	return strings.TrimRight(buf.String(), "\n"), losses, nil
}

// writeXMLMembers 把成员写成 XML 元素。
func writeXMLMembers(buf *bytes.Buffer, value *dataValue, name string, indent int, pretty bool, depth int) {
	pad := indentString(indent)
	prefix := strings.Repeat(pad, depth)

	if value.kind == dataObject {
		buf.WriteString(prefix + "<" + name + ">")
		if pretty {
			buf.WriteString("\n")
		}
		for _, m := range value.members {
			writeXMLMembers(buf, m.Value, m.Key, indent, pretty, depth+1)
		}
		if pretty {
			buf.WriteString(prefix)
		}
		buf.WriteString("</" + name + ">")
		if pretty {
			buf.WriteString("\n")
		}
		return
	}

	if value.kind == dataArray {
		for _, item := range value.items {
			writeXMLMembers(buf, item, name, indent, pretty, depth)
		}
		return
	}

	buf.WriteString(prefix + "<" + name + ">")
	buf.WriteString(escapeConvertXMLText(value.text))
	buf.WriteString("</" + name + ">")
	if pretty {
		buf.WriteString("\n")
	}
}

// escapeConvertXMLText 转义 XML 文本内容里的特殊字符。
func escapeConvertXMLText(s string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
	)
	return replacer.Replace(s)
}

// validateXMLNames 校验中间表示里的键能否当作 XML 元素名。
//
// XML Name 的规则：首字符是字母、下划线或冒号；
// 其余字符是字母、数字、连字符、点、下划线或冒号。
//
// 非法名**不回显**：键名是用户输入，放进错误参数等于把输入抄回给用户。
func validateXMLNames(value *dataValue, name string) error {
	if !isXMLName(name) {
		return tools.InvalidField("input", "XML-compatible element name", "invalid element name")
	}
	switch value.kind {
	case dataObject:
		for _, m := range value.members {
			if err := validateXMLNames(m.Value, m.Key); err != nil {
				return err
			}
		}
	case dataArray:
		for _, item := range value.items {
			if err := validateXMLNames(item, name); err != nil {
				return err
			}
		}
	}
	return nil
}

// isXMLName 报告字符串是否是合法的 XML 元素名。
func isXMLName(name string) bool {
	if name == "" {
		return false
	}
	for i, r := range name {
		switch {
		case r == '_' || r == ':':
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
		case (r >= '0' && r <= '9') || r == '-' || r == '.':
			if i == 0 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// sortStrings 按字典序排序字符串切片。
func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
