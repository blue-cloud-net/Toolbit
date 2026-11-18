package data

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// JSON Schema 校验的方言选项。
const (
	// JSONSchemaDraftAuto 表示按 Schema 自身的 `$schema` 选择方言；
	// 没有 `$schema` 时用最新方言（draft/2020-12）。
	JSONSchemaDraftAuto = "auto"
	// JSONSchemaDraft7 是 draft-07。
	JSONSchemaDraft7 = "draft7"
	// JSONSchemaDraft2019 是 draft/2019-09。
	JSONSchemaDraft2019 = "2019-09"
	// JSONSchemaDraft2020 是 draft/2020-12。
	JSONSchemaDraft2020 = "2020-12"
)

// JSON Schema 校验的限额。
const (
	// maxJSONSchemaBytes 是 Schema 的字节上限。
	maxJSONSchemaBytes = 256 * 1024
	// maxJSONSchemaInstanceBytes 是实例的字节上限。
	maxJSONSchemaInstanceBytes = 512 * 1024
	// defaultJSONSchemaMaxErrors 是返回错误条数的默认值。
	defaultJSONSchemaMaxErrors = 50
	// maxJSONSchemaMaxErrors 是返回错误条数的上限。
	maxJSONSchemaMaxErrors = 200
	// jsonSchemaTraversalFactor 是错误树遍历的放大倍数上限。
	//
	// 遍历在收集到上限的若干倍后停止，避免超大实例把 CPU 吃满。
	jsonSchemaTraversalFactor = 4
)

// jsonSchemaResourceURL 是 Schema 资源的占位地址。
//
// 它只是**标识**，不是可访问地址：编译器的出网加载器已被替换为
// 「拒绝一切外部引用」，因此不会向该地址发起任何请求。
const jsonSchemaResourceURL = "https://toolbit.invalid/schema.json"

// errJSONSchemaExternalRef 表示 Schema 引用了外部资源。
//
// 该错误只用于**分类**，不进对外文案。
var errJSONSchemaExternalRef = errors.New("external reference is not allowed")

// jsonSchemaKnownDialects 是本工具认识的方言地址。
//
// 键是去掉片段、统一 http/https 之后的地址；
// 值是对应的方言名。
var jsonSchemaKnownDialects = map[string]string{
	"json-schema.org/schema":               "draft/2020-12",
	"json-schema.org/draft/2020-12/schema": "draft/2020-12",
	"json-schema.org/draft/2019-09/schema": "draft/2019-09",
	"json-schema.org/draft-07/schema":      "draft-07",
	"json-schema.org/draft-06/schema":      "draft-06",
	"json-schema.org/draft-04/schema":      "draft-04",
}

// JSONSchemaDrafts 返回受支持的方言选项（顺序稳定）。
func JSONSchemaDrafts() []string {
	return []string{
		JSONSchemaDraftAuto,
		JSONSchemaDraft7,
		JSONSchemaDraft2019,
		JSONSchemaDraft2020,
	}
}

// JSONSchemaValidateRequest 是 json-schema-validate 工具的请求。
type JSONSchemaValidateRequest struct {
	// Schema 是 JSON Schema 文本。
	Schema string `json:"schema"`
	// Instance 是待校验的实例 JSON 文本。
	Instance string `json:"instance"`
	// Draft 是方言选项；默认 auto。
	Draft string `json:"draft"`
	// AssertFormat 是否强制启用 format 断言。
	//
	// 未勾选时按方言默认：draft-07 断言 format，
	// draft/2019-09 与 draft/2020-12 只把 format 当注解。
	AssertFormat bool `json:"assertFormat"`
	// MaxErrors 是返回的错误条数上限；默认 50，上限 200。
	MaxErrors int `json:"maxErrors"`
}

// JSONSchemaValidateResult 是 json-schema-validate 工具的响应。
type JSONSchemaValidateResult struct {
	// Valid 报告实例是否满足 Schema。
	Valid bool `json:"valid"`
	// RequestedDraft 是请求里指定的方言选项。
	RequestedDraft string `json:"requestedDraft"`
	// Dialect 是实际生效的方言。
	Dialect string `json:"dialect"`
	// DialectSource 说明方言来自哪里：`$schema` 或 `default`。
	DialectSource string `json:"dialectSource"`
	// Errors 是校验失败明细。
	Errors []JSONSchemaViolation `json:"errors"`
	// ErrorCount 是发现的违规总数。
	//
	// 可能大于 `len(Errors)`：明细受 `maxErrors` 限制。
	ErrorCount int `json:"errorCount"`
	// Truncated 报告明细是否被 `maxErrors` 截断。
	Truncated bool `json:"truncated"`
	// Stats 是输入规模统计。
	Stats JSONSchemaStats `json:"stats"`
}

// JSONSchemaViolation 是一条校验失败明细。
type JSONSchemaViolation struct {
	// InstancePath 是实例内的 JSON Pointer（RFC 6901）。
	InstancePath string `json:"instancePath"`
	// SchemaPath 是 Schema 内的 JSON Pointer。
	SchemaPath string `json:"schemaPath"`
	// Keyword 是失败的关键字，如 `type`、`required`、`minLength`。
	Keyword string `json:"keyword"`
	// Params 是该关键字的约束参数。
	//
	// 只含**结构化**信息（类型名、数量上限、缺失属性名），
	// **不含**实例里的字面量，因此不会回显用户数据。
	Params map[string]any `json:"params"`
}

// JSONSchemaStats 是输入规模统计。
type JSONSchemaStats struct {
	// SchemaBytes 是 Schema 的字节数。
	SchemaBytes int `json:"schemaBytes"`
	// InstanceBytes 是实例的字节数。
	InstanceBytes int `json:"instanceBytes"`
}

// Validate 做字段级校验。
func (r *JSONSchemaValidateRequest) Validate() error {
	if strings.TrimSpace(r.Schema) == "" {
		return tools.MissingField("schema")
	}
	if strings.TrimSpace(r.Instance) == "" {
		return tools.MissingField("instance")
	}
	draft := strings.ToLower(strings.TrimSpace(r.Draft))
	if draft != "" && !containsString(JSONSchemaDrafts(), draft) {
		return tools.InvalidField("draft", JSONSchemaDrafts(), draft)
	}
	if len(r.Schema) > maxJSONSchemaBytes {
		return toolerr.Newf(toolerr.CodeTooLarge, map[string]any{
			"field":    "schema",
			"maxBytes": maxJSONSchemaBytes,
		})
	}
	if len(r.Instance) > maxJSONSchemaInstanceBytes {
		return toolerr.Newf(toolerr.CodeTooLarge, map[string]any{
			"field":    "instance",
			"maxBytes": maxJSONSchemaInstanceBytes,
		})
	}
	if r.MaxErrors < 0 || r.MaxErrors > maxJSONSchemaMaxErrors {
		return tools.InvalidField("maxErrors", fmt.Sprintf("0..%d", maxJSONSchemaMaxErrors), r.MaxErrors)
	}
	return nil
}

// JSONSchemaValidate 用 JSON Schema 校验实例。
//
// 本工具**只做本地校验**：Schema 里的外部引用（`$ref` 指向别的地址）
// 一律拒绝，不会向任何地址发起请求。
//
// 响应只回显**结构**：失败位置（JSON Pointer）与失败关键字，
// 不回显实例里的字面量。
func JSONSchemaValidate(_ context.Context, req *JSONSchemaValidateRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	draft := strings.ToLower(strings.TrimSpace(req.Draft))
	if draft == "" {
		draft = JSONSchemaDraftAuto
	}
	limit := req.MaxErrors
	if limit == 0 {
		limit = defaultJSONSchemaMaxErrors
	}

	schemaDoc, err := jsonschema.UnmarshalJSON(strings.NewReader(req.Schema))
	if err != nil {
		return tools.Result{}, toolerr.Newf(toolerr.CodeInvalidJSON, map[string]any{
			"field": "schema",
		})
	}
	instance, err := jsonschema.UnmarshalJSON(strings.NewReader(req.Instance))
	if err != nil {
		return tools.Result{}, toolerr.Newf(toolerr.CodeInvalidJSON, map[string]any{
			"field": "instance",
		})
	}

	// 声明的方言必须**先**判定：编译器对未知 `$schema` 的处理
	// 与外部 `$ref` 一样是「加载失败」，两者必须区分开。
	declared, supported := jsonSchemaDeclaredDialect(schemaDoc)
	if !supported {
		return tools.Result{}, toolerr.Newf(toolerr.CodeUnsupportedVersion, map[string]any{
			"field": "draft",
		})
	}

	compiler := jsonschema.NewCompiler()
	// 拒绝一切外部引用：既不联网，也不读本地文件。
	compiler.UseLoader(jsonSchemaDenyLoader{})
	if err := applyJSONSchemaDraft(compiler, draft); err != nil {
		return tools.Result{}, err
	}
	if req.AssertFormat {
		compiler.AssertFormat()
	}
	if err := compiler.AddResource(jsonSchemaResourceURL, schemaDoc); err != nil {
		return tools.Result{}, toolerr.Newf(toolerr.CodeInvalidField, map[string]any{
			"field":  "schema",
			"reason": "schema-compile-failed",
		})
	}
	compiled, err := compiler.Compile(jsonSchemaResourceURL)
	if err != nil {
		return tools.Result{}, jsonSchemaCompileError(err)
	}

	result := JSONSchemaValidateResult{
		Valid:          true,
		RequestedDraft: draft,
		Dialect:        jsonSchemaDialect(compiled.DraftVersion),
		DialectSource:  jsonSchemaDialectSource(declared),
		Errors:         []JSONSchemaViolation{},
		Stats: JSONSchemaStats{
			SchemaBytes:   len(req.Schema),
			InstanceBytes: len(req.Instance),
		},
	}

	validationErr := compiled.Validate(instance)
	if validationErr == nil {
		return tools.Result{Data: result}, nil
	}

	var verr *jsonschema.ValidationError
	if !errors.As(validationErr, &verr) {
		return tools.Result{}, toolerr.Newf(toolerr.CodeInvalidField, map[string]any{
			"field":  "instance",
			"reason": "validation-failed",
		})
	}
	result.Valid = false
	result.Errors, result.ErrorCount, result.Truncated = collectJSONSchemaViolations(verr, limit)
	return tools.Result{Data: result}, nil
}

// applyJSONSchemaDraft 设置默认方言。
func applyJSONSchemaDraft(compiler *jsonschema.Compiler, draft string) error {
	switch draft {
	case JSONSchemaDraft7:
		compiler.DefaultDraft(jsonschema.Draft7)
	case JSONSchemaDraft2019:
		compiler.DefaultDraft(jsonschema.Draft2019)
	case JSONSchemaDraft2020:
		compiler.DefaultDraft(jsonschema.Draft2020)
	case JSONSchemaDraftAuto:
		// 用库内置的「最新方言」作为缺省。
	default:
		return tools.InvalidField("draft", JSONSchemaDrafts(), draft)
	}
	return nil
}

// jsonSchemaDenyLoader 拒绝一切外部资源加载。
type jsonSchemaDenyLoader struct{}

// Load 一律失败。
func (jsonSchemaDenyLoader) Load(string) (any, error) {
	return nil, errJSONSchemaExternalRef
}

// jsonSchemaCompileError 把编译错误映射为工具错误码。
//
// 映射顺序：外部引用 → 方言不支持 → 其它编译失败。
// 编译错误文本**可能**含 Schema 原文，因此只保留**固定**的原因标记。
func jsonSchemaCompileError(err error) *toolerr.Error {
	var loadErr *jsonschema.LoadURLError
	if errors.As(err, &loadErr) {
		if errors.Is(loadErr.Err, errJSONSchemaExternalRef) {
			return toolerr.Newf(toolerr.CodeInvalidField, map[string]any{
				"field":  "schema",
				"reason": "external-reference-not-allowed",
			})
		}
		// 走到这里说明 `$schema` 指向了一个本工具不认识的方言。
		return toolerr.Newf(toolerr.CodeUnsupportedVersion, map[string]any{
			"field": "draft",
		})
	}
	var draftErr *jsonschema.UnsupportedDraftError
	if errors.As(err, &draftErr) {
		return toolerr.Newf(toolerr.CodeUnsupportedVersion, map[string]any{
			"field": "draft",
		})
	}
	return toolerr.Newf(toolerr.CodeInvalidField, map[string]any{
		"field":  "schema",
		"reason": "schema-compile-failed",
	})
}

// jsonSchemaDialect 把库内部的版本号转成方言名。
func jsonSchemaDialect(version int) string {
	switch version {
	case 4:
		return "draft-04"
	case 6:
		return "draft-06"
	case 7:
		return "draft-07"
	case 2019:
		return "draft/2019-09"
	case 2020:
		return "draft/2020-12"
	default:
		return fmt.Sprintf("draft-%d", version)
	}
}

// jsonSchemaDeclaredDialect 取出 Schema 声明的 `$schema`。
//
// 返回声明的方言名（未声明时为空串）与该声明是否受支持。
func jsonSchemaDeclaredDialect(doc any) (string, bool) {
	obj, ok := doc.(map[string]any)
	if !ok {
		return "", true
	}
	raw, ok := obj["$schema"].(string)
	if !ok {
		return "", true
	}
	base, _, _ := strings.Cut(raw, "#")
	base = strings.TrimSuffix(strings.TrimSpace(base), "/")
	lower := strings.ToLower(base)
	lower = strings.TrimPrefix(lower, "https://")
	lower = strings.TrimPrefix(lower, "http://")
	name, supported := jsonSchemaKnownDialects[lower]
	if !supported {
		return "", false
	}
	return name, true
}

// jsonSchemaDialectSource 判断方言是来自 `$schema` 还是缺省值。
func jsonSchemaDialectSource(declared string) string {
	if declared != "" {
		return "$schema"
	}
	return "default"
}

// collectJSONSchemaViolations 收集校验失败明细。
//
// 只收集**叶子**错误：组合关键字（allOf / anyOf / oneOf / not）的
// 具体失败由其子节点给出。
//
// 返回明细、违规总数与是否被截断。
func collectJSONSchemaViolations(root *jsonschema.ValidationError, limit int) ([]JSONSchemaViolation, int, bool) {
	violations := []JSONSchemaViolation{}
	total := 0
	cap := limit * jsonSchemaTraversalFactor
	if cap < limit {
		cap = limit
	}

	var walk func(node *jsonschema.ValidationError)
	walk = func(node *jsonschema.ValidationError) {
		if node == nil || total >= cap {
			return
		}
		if isJSONSchemaGroup(node.ErrorKind) {
			for _, cause := range node.Causes {
				walk(cause)
			}
			return
		}
		total++
		if len(violations) >= limit {
			return
		}
		violations = append(violations, JSONSchemaViolation{
			InstancePath: jsonPointer(node.InstanceLocation),
			SchemaPath:   jsonSchemaFragment(node.SchemaURL),
			Keyword:      jsonSchemaKeyword(node.ErrorKind),
			Params:       jsonSchemaParams(node.ErrorKind),
		})
	}
	walk(root)

	return violations, total, total > len(violations)
}

// isJSONSchemaGroup 判断该 kind 是组合节点（需要下钻到子错误）。
func isJSONSchemaGroup(k jsonschema.ErrorKind) bool {
	switch k.(type) {
	case *kind.Group, *kind.Not, *kind.AllOf, *kind.AnyOf, *kind.OneOf,
		*kind.FalseSchema, *kind.RefCycle, *kind.Schema,
		*kind.InvalidJsonValue, *kind.ContentSchema:
		return true
	default:
		return false
	}
}

// jsonSchemaKeyword 取关键字名。
func jsonSchemaKeyword(k jsonschema.ErrorKind) string {
	path := k.KeywordPath()
	if len(path) == 0 {
		return ""
	}
	return path[len(path)-1]
}

// jsonSchemaFragment 从 Schema 的绝对地址里取出片段（JSON Pointer）。
func jsonSchemaFragment(schemaURL string) string {
	idx := strings.Index(schemaURL, "#")
	if idx < 0 {
		return ""
	}
	return schemaURL[idx+1:]
}

// jsonPointer 把路径片段转成 JSON Pointer。
func jsonPointer(tokens []string) string {
	if len(tokens) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, token := range tokens {
		sb.WriteByte('/')
		sb.WriteString(strings.ReplaceAll(strings.ReplaceAll(token, "~", "~0"), "/", "~1"))
	}
	return sb.String()
}

// jsonSchemaParams 提取关键字的结构化约束参数。
//
// 只取**约束侧**（Schema 声明的值）与**数量/类型**信息，
// 绝不取实例里的字面量。
func jsonSchemaParams(k jsonschema.ErrorKind) map[string]any {
	params := map[string]any{}
	switch t := k.(type) {
	case *kind.Type:
		params["expected"] = t.Want
		params["actual"] = t.Got
	case *kind.MinLength:
		params["limit"] = t.Want
	case *kind.MaxLength:
		params["limit"] = t.Want
	case *kind.MinItems:
		params["limit"] = t.Want
	case *kind.MaxItems:
		params["limit"] = t.Want
	case *kind.MinProperties:
		params["limit"] = t.Want
	case *kind.MaxProperties:
		params["limit"] = t.Want
	case *kind.Minimum:
		params["limit"] = ratToString(t.Want)
	case *kind.Maximum:
		params["limit"] = ratToString(t.Want)
	case *kind.ExclusiveMinimum:
		params["limit"] = ratToString(t.Want)
	case *kind.ExclusiveMaximum:
		params["limit"] = ratToString(t.Want)
	case *kind.MultipleOf:
		params["limit"] = ratToString(t.Want)
	case *kind.Required:
		params["missing"] = t.Missing
	case *kind.DependentRequired:
		params["missing"] = t.Missing
	case *kind.Pattern:
		params["pattern"] = t.Want
	case *kind.Format:
		params["format"] = t.Want
	case *kind.AdditionalItems:
		params["count"] = t.Count
	case *kind.AdditionalProperties:
		params["count"] = len(t.Properties)
	case *kind.MinContains:
		params["limit"] = t.Want
	case *kind.MaxContains:
		params["limit"] = t.Want
	}
	return params
}

// ratToString 把有理数转成可读文本。
func ratToString(v *big.Rat) string {
	if v == nil {
		return ""
	}
	if v.IsInt() {
		return v.Num().String()
	}
	return v.FloatString(10)
}
