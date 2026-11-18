package data

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// 目标语言。
const (
	// LangTypeScript 是 TypeScript。
	LangTypeScript = "typescript"
	// LangGo 是 Go。
	LangGo = "go"
	// LangRust 是 Rust。
	LangRust = "rust"
	// LangJava 是 Java。
	LangJava = "java"
)

// JSONToTypesLanguage 返回受支持的目标语言（顺序稳定）。
func JSONToTypesLanguage() []string {
	return []string{LangTypeScript, LangGo, LangRust, LangJava}
}

// JSONToTypesRequest 是 json-to-types 工具的请求。
type JSONToTypesRequest struct {
	// Input 是 JSON 文本。
	Input string `json:"input"`
	// Language 是目标语言；默认 typescript。
	Language string `json:"language"`
	// RootName 是根类型名；默认 Root。
	RootName string `json:"rootName"`
}

// JSONToTypesResult 是 json-to-types 工具的响应。
type JSONToTypesResult struct {
	// Language 是目标语言。
	Language string `json:"language"`
	// Output 是生成的类型定义。
	Output string `json:"output"`
	// TypeCount 是生成的类型数量。
	TypeCount int `json:"typeCount"`
}

// maxJSONToTypesBytes 是输入 JSON 的字节上限。
const maxJSONToTypesBytes = 512 * 1024

// JSONToTypes 由 JSON 样本生成语言类型定义。
//
// 这是**结构推断**，不是完整模式推导：生成的类型反映样本里出现过的字段。
func JSONToTypes(_ context.Context, req *JSONToTypesRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	language := req.Language
	if language == "" {
		language = LangTypeScript
	}

	var value any
	if err := tools.ParseSingleJSON(req.Input, &value); err != nil {
		if tools.IsTrailingJSON(err) {
			return tools.Result{}, tools.InvalidField("input", "single JSON value", "trailing content")
		}
		return tools.Result{}, tools.InvalidField("input", "valid JSON", "parse error")
	}

	gen := newTypeGenerator(language)

	// 根类型名必须**先清洗**再用：原值可能是「1Root」或含空格。
	rootName := gen.typeName(req.RootName, "Root")

	rootType := gen.infer(rootName, value)
	if _, defined := gen.types[rootName]; !defined {
		switch language {
		case LangGo:
			gen.addType(rootName, "type "+rootName+" = "+gen.goType(rootType))
		case LangTypeScript:
			gen.addType(rootName, "export type "+rootName+" = "+gen.tsType(rootType)+";")
		case LangJava:
			gen.addType(rootName, "public class "+rootName+" { public "+gen.javaType(rootType)+" value; }")
		}
	}

	lines := []string{}
	switch language {
	case LangGo:
		lines = append(lines, "package main", "")
		for _, name := range gen.order {
			lines = append(lines, gen.types[name])
			lines = append(lines, "")
		}
		lines = append(lines, "var _ "+rootType)
	case LangRust:
		for _, name := range gen.order {
			lines = append(lines, gen.types[name])
			lines = append(lines, "")
		}
		// 根类型名与别名同名时**不能**再输出别名：
		// `pub struct Root` 与 `pub type Root = Root` 同时存在无法编译。
		if rootType != rootName {
			lines = append(lines, "pub type "+rootName+" = "+gen.rustType(rootType)+";")
		}
	case LangJava:
		lines = append(lines,
			"import java.util.ArrayList;",
			"import java.util.List;",
			"import java.util.Map;", "")
		for _, name := range gen.order {
			lines = append(lines, gen.types[name])
			lines = append(lines, "")
		}
	default:
		for _, name := range gen.order {
			lines = append(lines, gen.types[name])
			lines = append(lines, "")
		}
	}

	return tools.Result{Data: JSONToTypesResult{
		Language:  language,
		Output:    strings.Join(lines, "\n"),
		TypeCount: len(gen.order),
	}}, nil
}

// ── 类型模型 ──────────────────────────────────────────────────────────

// fieldShape 是一个字段的形状。
type fieldShape struct {
	// jsonName 是原始 JSON 键。
	jsonName string
	// name 是目标语言里的标识符。
	name string
	// types 是该字段出现过的类型（可能是多个，用于异构合并）。
	types []string
	// optional 为真表示该字段并非在所有样本里都出现。
	optional bool
}

// objectShape 是一个对象类型的形状。
type objectShape struct {
	// name 是类型名。
	name string
	// fields 是按首次出现顺序排列的字段。
	fields []*fieldShape
	// index 是 JSON 键 → 字段的索引。
	index   map[string]*fieldShape
	samples int
}

// typeGenerator 负责推断与渲染类型。
type typeGenerator struct {
	// language 是目标语言。
	language string
	// types 是类型名到定义文本的映射。
	types map[string]string
	// order 是类型定义的输出顺序。
	order []string
	// objects 是对象类型的形状（字段可跨样本合并）。
	objects map[string]*objectShape
	// usedNames 是已占用的类型名（用于去重）。
	usedNames   map[string]bool
	nestedNames map[string]string
	// usedFields 是已占用的字段标识符（用于去重）。
	usedFields map[string]bool
}

// newTypeGenerator 创建一个生成器。
func newTypeGenerator(language string) *typeGenerator {
	return &typeGenerator{
		language:    language,
		types:       map[string]string{},
		objects:     map[string]*objectShape{},
		usedNames:   map[string]bool{},
		nestedNames: map[string]string{},
		usedFields:  map[string]bool{},
	}
}

// infer 推断一个值对应的类型名。
func (g *typeGenerator) infer(name string, value any) string {
	switch typed := value.(type) {
	case map[string]any:
		return g.inferObject(name, typed)
	case []any:
		return g.inferArray(name, typed)
	case string:
		return "string"
	case bool:
		return "boolean"
	case json.Number:
		return "number"
	case float64:
		return "number"
	case nil:
		return "null"
	default:
		return "unknown"
	}
}

// inferObject 推断对象类型。
//
// 同一个类型名被**多次**推断时（异构数组的元素、重复出现的嵌套对象）
// 字段会被**合并**：新对象缺少的既有字段标为可选，
// 同名字段的多个类型合并为联合类型。
func (g *typeGenerator) inferObject(name string, value map[string]any) string {
	shape := g.shape(name)
	shape.samples++

	keys := make([]string, 0, len(value))
	for key := range value {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, key := range keys {
		fieldType := g.infer(g.nestedName(name, key), value[key])
		shape.merge(g, key, fieldType)
	}

	// 本次没出现的既有字段 → 可选（异构对象合并的场景）。
	present := map[string]bool{}
	for _, key := range keys {
		present[key] = true
	}
	shape.markOptional(present)

	g.renderObject(shape)
	return name
}

// shape 取得（或创建）对象类型的形状。
func (g *typeGenerator) shape(name string) *objectShape {
	if shape, ok := g.objects[name]; ok {
		return shape
	}
	shape := &objectShape{name: name, index: map[string]*fieldShape{}}
	g.objects[name] = shape
	return shape
}

// merge 把一个字段并入形状。
//
// 字段类型有多个时合并为联合类型；
// 字段在既有形状里存在但本次没出现 → 标为可选。
func (s *objectShape) merge(g *typeGenerator, key, fieldType string) {
	field, ok := s.index[key]
	if !ok {
		field = &fieldShape{jsonName: key, name: g.fieldName(key), optional: s.samples > 1}
		s.index[key] = field
		s.fields = append(s.fields, field)
	}
	if !containsString(field.types, fieldType) {
		field.types = append(field.types, fieldType)
	}
}

// markOptional 把本次未出现的既有字段标为可选。
func (s *objectShape) markOptional(present map[string]bool) {
	for _, field := range s.fields {
		if !present[field.jsonName] {
			field.optional = true
		}
	}
}

// inferArray 推断数组类型。
func (g *typeGenerator) inferArray(name string, value []any) string {
	if len(value) == 0 {
		g.addType(name, g.renderArrayAlias(name, "unknown"))
		return name
	}

	// 元素全是对象时：**先合并**所有元素的字段，再统一渲染。
	if objects, ok := allObjects(value); ok {
		return g.inferObjectArray(name, objects)
	}

	// 其余情况：逐项推断并合并类型（同名字段的不同类型用联合类型表示）。
	itemTypes := []string{}
	for _, item := range value {
		itemType := g.infer(g.nestedName(name, "Item"), item)
		if !containsString(itemTypes, itemType) {
			itemTypes = append(itemTypes, itemType)
		}
	}

	elementType := itemTypes[0]
	if len(itemTypes) > 1 {
		elementType = g.union(itemTypes)
	}

	g.addType(name, g.renderArrayAlias(name, elementType))
	return name
}

// inferObjectArray 推断「元素全是对象」的数组。
//
// 所有元素的字段会被合并：只出现在部分元素里的字段标为可选。
func (g *typeGenerator) inferObjectArray(name string, objects []map[string]any) string {
	itemName := g.nestedName(name, "Item")
	shape := g.shape(itemName)

	// counts 记录每个键在多少个元素里出现：
	// 出现次数少于元素总数的字段是**可选**的。
	counts := map[string]int{}
	for _, object := range objects {
		for key := range object {
			counts[key]++
		}
	}

	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, key := range keys {
		types := []string{}
		for _, object := range objects {
			value, ok := object[key]
			if !ok {
				continue
			}
			fieldType := g.infer(g.nestedName(itemName, key), value)
			if !containsString(types, fieldType) {
				types = append(types, fieldType)
			}
		}
		if len(types) == 0 {
			continue
		}
		fieldType := types[0]
		if len(types) > 1 {
			fieldType = g.union(types)
		}
		shape.merge(g, key, fieldType)
	}

	// 只在部分元素里出现的字段标为可选。
	for _, field := range shape.fields {
		if counts[field.jsonName] < len(objects) {
			field.optional = true
		}
	}

	g.renderObject(shape)
	g.addType(name, g.renderArrayAlias(name, itemName))
	return name
}

// allObjects 报告数组元素是否全是对象。
func allObjects(value []any) ([]map[string]any, bool) {
	objects := make([]map[string]any, 0, len(value))
	for _, item := range value {
		object, ok := item.(map[string]any)
		if !ok {
			return nil, false
		}
		objects = append(objects, object)
	}
	return objects, true
}

// nestedName 生成嵌套类型名。
func (g *typeGenerator) nestedName(parent, child string) string {
	key := parent + "\x00" + child
	if existing, ok := g.nestedNames[key]; ok {
		return existing
	}
	clean := sanitizeTypeName(child)
	if clean == "" {
		clean = "Item"
	}
	name := g.uniqueTypeName(parent + upperFirst(clean))
	g.nestedNames[key] = name
	return name
}

// uniqueTypeName 保证类型名唯一（清洗碰撞时加数字后缀）。
func (g *typeGenerator) uniqueTypeName(name string) string {
	if !g.usedNames[name] {
		g.usedNames[name] = true
		return name
	}
	for i := 2; ; i++ {
		candidate := name + itoa(i)
		if !g.usedNames[candidate] {
			g.usedNames[candidate] = true
			return candidate
		}
	}
}

// typeName 生成并校验一个类型名。
//
// rootName 只验证清洗后非空却使用原值，会生成非法代码
// （「1Root」或含空格的名称）。这里**先清洗再使用**。
func (g *typeGenerator) typeName(raw, fallback string) string {
	if strings.TrimSpace(raw) == "" {
		raw = fallback
	}
	name := sanitizeTypeName(raw)
	if name == "" {
		name = fallback
	}
	if isReservedWord(g.language, name) {
		name += "Type"
	}
	if name[0] >= '0' && name[0] <= '9' {
		name = "T" + name
	}
	return g.uniqueTypeName(name)
}

// fieldName 生成字段标识符。
//
// 清洗后的名字必须：
//   - 是合法标识符（不能以数字开头）；
//   - 不是目标语言的保留字；
//   - 与其它字段**不碰撞**（a-b 与 ab 都会清洗成 ab）。
func (g *typeGenerator) fieldName(raw string) string {
	name := sanitizeFieldName(raw)
	if name == "" {
		name = "field"
	}
	if isReservedWord(g.language, name) {
		name += "Field"
	}
	if g.language == LangGo {
		name = upperFirst(name)
	}
	if name[0] >= '0' && name[0] <= '9' {
		name = "f" + name
	}
	key := g.language + "\x00" + name
	if _, exists := g.usedFields[key]; exists {
		for i := 2; ; i++ {
			candidate := name + itoa(i)
			candidateKey := g.language + "\x00" + candidate
			if _, taken := g.usedFields[candidateKey]; !taken {
				g.usedFields[candidateKey] = true
				return candidate
			}
		}
	}
	g.usedFields[key] = true
	return name
}

// addType 登记类型定义。
func (g *typeGenerator) addType(name, definition string) {
	if _, ok := g.types[name]; ok {
		return
	}
	g.types[name] = definition
	g.order = append(g.order, name)
}

// renderObject 渲染对象类型定义（形状已合并完毕）。
func (g *typeGenerator) renderObject(shape *objectShape) {
	fields := make([]string, 0, len(shape.fields))
	for _, field := range shape.fields {
		fieldType := field.types[0]
		if len(field.types) > 1 {
			fieldType = g.union(field.types)
		}
		fields = append(fields, g.renderField(field, fieldType))
	}

	name := shape.name
	var definition string
	switch g.language {
	case LangGo:
		lines := []string{"type " + name + " struct {"}
		for _, field := range fields {
			lines = append(lines, "\t"+field)
		}
		lines = append(lines, "}")
		definition = strings.Join(lines, "\n")
	case LangRust:
		lines := []string{"#[derive(Debug, Clone, serde::Serialize, serde::Deserialize)]", "pub struct " + name + " {"}
		for _, field := range fields {
			lines = append(lines, "\t"+field)
		}
		lines = append(lines, "}")
		definition = strings.Join(lines, "\n")
	case LangJava:
		lines := []string{"public class " + name + " {"}
		for _, field := range fields {
			lines = append(lines, "\t"+field+";")
		}
		lines = append(lines, "}")
		definition = strings.Join(lines, "\n")
	default:
		lines := []string{"export interface " + name + " {"}
		for _, field := range fields {
			lines = append(lines, "\t"+field)
		}
		lines = append(lines, "}")
		definition = strings.Join(lines, "\n")
	}
	if _, exists := g.types[name]; exists {
		g.types[name] = definition
	} else {
		g.addType(name, definition)
	}
}

// renderArrayAlias 渲染数组类型别名。
//
// 元素类型必须先映射到目标语言的类型名：
// Rust 的 `number` 要变成 `f64`，Java 的 `number` 要变成 `Double`。
func (g *typeGenerator) renderArrayAlias(name, element string) string {
	switch g.language {
	case LangGo:
		return "type " + name + " []" + g.goType(element)
	case LangRust:
		return "pub type " + name + " = Vec<" + g.rustType(element) + ">;"
	case LangJava:
		return "public class " + name + " extends ArrayList<" +
			g.javaBoxedType(element) + "> {}"
	default:
		if element == "null" {
			return "export type " + name + " = Array<null>;"
		}
		return "export type " + name + " = " + g.tsType(element) + "[];"
	}
}

// renderField 渲染单个字段。
//
// 字段名被清洗时，必须保留**原 JSON 键**的映射：
//   - TypeScript：属性名加引号即可（`"a-b": string`），
//     原名天然保留，无需额外映射；
//   - Go：json tag 保留原名；
//   - Rust：serde 的 rename 属性保留原名；
//   - Java：没有内建的 JSON 映射，用注释标出原名。
func (g *typeGenerator) renderField(field *fieldShape, fieldType string) string {
	key := field.jsonName
	name := field.name

	switch g.language {
	case LangGo:
		goName := upperFirst(name)
		goType := g.goType(fieldType)
		if field.optional {
			// 可选字段用指针 + omitempty 表达。
			goType = "*" + goType
			return goName + " " + goType + " " + jsonFieldTag(key+",omitempty")
		}
		return goName + " " + goType + " " + jsonFieldTag(key)
	case LangRust:
		rustType := g.rustType(fieldType)
		if field.optional {
			rustType = "Option<" + rustType + ">"
		}
		if name == key {
			return name + ": " + rustType + ","
		}
		return "#[serde(rename = " + strconv.Quote(key) + ")]\n\t" + name + ": " + rustType + ","
	case LangJava:
		javaType := g.javaType(fieldType)
		if name != key {
			return "// JSON key: " + strconv.Quote(key) + "\n\tpublic " + javaType + " " + name
		}
		return "public " + javaType + " " + name
	default:
		tsType := g.tsType(fieldType)
		// 合法标识符直接用；否则加引号保留原名。
		prop := name
		if !isValidIdentifier(key) {
			prop = strconv.Quote(key)
		} else if name != key {
			prop = strconv.Quote(key)
		}
		if field.optional {
			return prop + "?: " + tsType
		}
		return prop + ": " + tsType
	}
}

// tsType 把类型名转成 TypeScript 类型。
func (g *typeGenerator) tsType(name string) string {
	switch name {
	case "string":
		return "string"
	case "number":
		return "number"
	case "boolean":
		return "boolean"
	case "null":
		return "null"
	default:
		return name
	}
}

// goType 把类型名转成 Go 类型。
func (g *typeGenerator) goType(name string) string {
	switch name {
	case "string":
		return "string"
	case "number":
		return "float64"
	case "boolean":
		return "bool"
	case "null", "unknown":
		return "any"
	default:
		if strings.HasPrefix(name, "[]") {
			return "[]" + g.goType(strings.TrimPrefix(name, "[]"))
		}
		return name
	}
}

// rustType 把类型名转成 Rust 类型。
func (g *typeGenerator) rustType(name string) string {
	switch name {
	case "string":
		return "String"
	case "number":
		return "f64"
	case "boolean":
		return "bool"
	case "null":
		return "Option<serde_json::Value>"
	case "unknown":
		return "serde_json::Value"
	default:
		if strings.HasPrefix(name, "[]") {
			return "Vec<" + g.rustType(strings.TrimPrefix(name, "[]")) + ">"
		}
		return name
	}
}

// javaType 把类型名转成 Java 类型。
func (g *typeGenerator) javaType(name string) string {
	switch name {
	case "string":
		return "String"
	case "number":
		return "double"
	case "boolean":
		return "boolean"
	case "null", "unknown":
		return "Object"
	default:
		if strings.HasPrefix(name, "[]") {
			return "List<" + g.javaType(strings.TrimPrefix(name, "[]")) + ">"
		}
		return name
	}
}

// javaBoxedType 把类型名转成 Java 的**装箱**类型。
//
// 泛型参数不能用基本类型（List<double> 非法），必须用包装类。
func (g *typeGenerator) javaBoxedType(name string) string {
	switch name {
	case "string":
		return "String"
	case "number":
		return "Double"
	case "boolean":
		return "Boolean"
	case "null", "unknown":
		return "Object"
	default:
		return name
	}
}

// union 合并多个类型。
func (g *typeGenerator) union(types []string) string {
	switch g.language {
	case LangGo:
		return "any"
	case LangRust:
		return "serde_json::Value"
	case LangJava:
		return "Object"
	default:
		return strings.Join(types, " | ")
	}
}

// sanitizeTypeName 把字段名转成合法的类型名片段（只保留 ASCII 字母数字）。
func sanitizeTypeName(raw string) string {
	out := []rune{}
	for _, r := range raw {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			out = append(out, r)
		}
	}
	return string(out)
}

// sanitizeFieldName 把字段名转成合法的标识符。
func sanitizeFieldName(raw string) string {
	clean := sanitizeTypeName(raw)
	if clean == "" {
		return ""
	}
	if raw[0] >= '0' && raw[0] <= '9' {
		clean = "f" + clean
	}
	return clean
}

// isValidIdentifier 报告字符串是否是合法的（ASCII）标识符。
func isValidIdentifier(raw string) bool {
	if raw == "" {
		return false
	}
	for i, r := range raw {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '_':
		case r >= '0' && r <= '9':
			if i == 0 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// isReservedWord 报告标识符在目标语言里是否是保留字。
func isReservedWord(language, name string) bool {
	words, ok := reservedWords[language]
	if !ok {
		return false
	}
	return words[name]
}

// reservedWords 是各语言的保留字表。
//
// 保留字不能直接当标识符：生成的代码会无法编译。
var reservedWords = map[string]map[string]bool{
	LangTypeScript: reservedSet(
		"any", "boolean", "constructor", "declare", "get", "module", "namespace",
		"never", "number", "readonly", "require", "set", "string", "symbol",
		"type", "undefined", "unknown", "void", "null", "true", "false",
		"class", "enum", "interface", "implements", "package", "private",
		"protected", "public", "static", "yield", "let", "await", "async",
		"export", "import", "from", "as", "function", "return", "if", "else",
		"for", "while", "do", "switch", "case", "default", "break", "continue",
		"new", "delete", "typeof", "instanceof", "in", "of", "this", "super",
		"extends", "abstract", "keyof", "infer", "is", "asserts", "satisfies",
	),
	LangGo: reservedSet(
		"break", "case", "chan", "const", "continue", "default", "defer", "else",
		"fallthrough", "for", "func", "go", "goto", "if", "import", "interface",
		"map", "package", "range", "return", "select", "struct", "switch", "type",
		"var", "bool", "byte", "complex64", "complex128", "error", "float32",
		"float64", "int", "int8", "int16", "int32", "int64", "rune", "string",
		"uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "true", "false",
		"iota", "nil", "append", "cap", "close", "complex", "copy", "delete",
		"imag", "len", "make", "new", "panic", "print", "println", "real",
		"recover", "any", "bool", "comparable",
	),
	LangRust: reservedSet(
		"as", "async", "await", "break", "const", "continue", "crate", "dyn",
		"else", "enum", "extern", "false", "fn", "for", "if", "impl", "in",
		"let", "loop", "match", "mod", "move", "mut", "pub", "ref", "return",
		"self", "Self", "static", "struct", "super", "trait", "true", "type",
		"unsafe", "use", "where", "while", "abstract", "become", "box", "do",
		"final", "macro", "override", "priv", "typeof", "unsized", "virtual",
		"yield", "try", "String", "Vec", "Option", "Result", "Box",
	),
	LangJava: reservedSet(
		"abstract", "assert", "boolean", "break", "byte", "case", "catch",
		"char", "class", "const", "continue", "default", "do", "double", "else",
		"enum", "extends", "final", "finally", "float", "for", "goto", "if",
		"implements", "import", "instanceof", "int", "interface", "long",
		"native", "new", "package", "private", "protected", "public", "return",
		"short", "static", "strictfp", "super", "switch", "synchronized",
		"this", "throw", "throws", "transient", "try", "void", "volatile",
		"while", "true", "false", "null", "var", "record", "String", "Integer",
		"Object", "List", "Map", "Boolean", "Double",
	),
}

// reservedSet 把词表转成集合。
func reservedSet(words ...string) map[string]bool {
	out := make(map[string]bool, len(words))
	for _, word := range words {
		out[word] = true
	}
	return out
}

// upperFirst 把首字母转成大写。
func upperFirst(value string) string {
	if value == "" {
		return value
	}
	runes := []rune(value)
	runes[0] = []rune(strings.ToUpper(string(runes[0])))[0]
	return string(runes)
}

// Validate 做字段级校验。
func (r *JSONToTypesRequest) Validate() error {
	language := r.Language
	if language == "" {
		language = LangTypeScript
	}
	if !containsString(JSONToTypesLanguage(), language) {
		return tools.InvalidField("language", JSONToTypesLanguage(), language)
	}
	if strings.TrimSpace(r.Input) == "" {
		return tools.MissingField("input")
	}
	if len(r.Input) > maxJSONToTypesBytes {
		return tools.InvalidField("input", []int{0, maxJSONToTypesBytes}, len(r.Input))
	}
	if r.RootName != "" && sanitizeTypeName(r.RootName) == "" {
		return tools.InvalidField("rootName", "alphanumeric name", "invalid format")
	}
	return nil
}

// jsonFieldTag 对特殊键名使用解释字符串，防止反引号、引号或换行破坏 Go 语法。
func jsonFieldTag(key string) string {
	tag := "json:" + strconv.Quote(key)
	if strings.ContainsAny(key, "`\"\\\n\r\t") {
		return strconv.Quote(tag)
	}
	return "`" + tag + "`"
}
