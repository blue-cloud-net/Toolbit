package formatting

import (
	"context"
	"encoding/xml"
	"errors"
	"io"
	"strings"

	"github.com/knroy/go-xml/v2/xdm"
	"github.com/knroy/go-xml/v2/xsd"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// XML Schema 版本。
const (
	// XMLSchemaVersion10 是 XSD 1.0（默认）。
	XMLSchemaVersion10 = "1.0"
	// XMLSchemaVersion11 是 XSD 1.1。
	XMLSchemaVersion11 = "1.1"
)

// XML Schema 校验的限额。
const (
	// maxXMLSchemaBytes 是 XSD 模式的字节上限。
	maxXMLSchemaBytes = 256 * 1024
	// maxXMLSchemaInstanceBytes 是待校验 XML 的字节上限。
	maxXMLSchemaInstanceBytes = 512 * 1024
	// defaultXMLSchemaMaxErrors 是返回错误条数的默认值。
	defaultXMLSchemaMaxErrors = 50
	// maxXMLSchemaMaxErrors 是返回错误条数的上限。
	maxXMLSchemaMaxErrors = 200
)

// XMLSchemaVersions 返回受支持的 XSD 版本（顺序稳定）。
func XMLSchemaVersions() []string {
	return []string{XMLSchemaVersion10, XMLSchemaVersion11}
}

// XMLSchemaValidateRequest 是 xml-schema-validate 工具的请求。
type XMLSchemaValidateRequest struct {
	// Schema 是 XSD 模式文本。
	Schema string `json:"schema"`
	// Instance 是待校验的 XML 文档。
	Instance string `json:"instance"`
	// Version 是 XSD 版本；默认 1.0。
	Version string `json:"version"`
	// MaxErrors 是返回的错误条数上限；默认 50，上限 200。
	MaxErrors int `json:"maxErrors"`
}

// XMLSchemaValidateResult 是 xml-schema-validate 工具的响应。
type XMLSchemaValidateResult struct {
	// Valid 报告实例是否满足 Schema。
	Valid bool `json:"valid"`
	// Version 是实际生效的 XSD 版本。
	Version string `json:"version"`
	// Errors 是校验失败明细；恒为数组，不会是 null。
	Errors []XMLSchemaViolation `json:"errors"`
	// ErrorCount 是发现的违规总数。
	//
	// 可能大于 `len(Errors)`：明细受 `maxErrors` 限制。
	ErrorCount int `json:"errorCount"`
	// Truncated 报告明细是否被 `maxErrors` 截断。
	Truncated bool `json:"truncated"`
	// Stats 是输入规模统计。
	Stats XMLSchemaStats `json:"stats"`
}

// XMLSchemaViolation 是一条校验失败明细。
//
// 只含**位置**与**原因**，**不回显**实例里的字面量。
type XMLSchemaViolation struct {
	// Code 是规范定义的错误码，如 `cvc-complex-type.2.4.a`。
	Code string `json:"code"`
	// Message 是失败原因（英文，不含用户数据）。
	Message string `json:"message"`
	// Path 是实例内的元素路径，如 `/root/item[2]`。
	Path string `json:"path"`
	// Line 是出错行号；无法定位时为 0。
	Line int `json:"line"`
	// Column 是出错列号；无法定位时为 0。
	Column int `json:"column"`
}

// XMLSchemaStats 是输入规模统计。
type XMLSchemaStats struct {
	// SchemaBytes 是 XSD 模式的字节数。
	SchemaBytes int `json:"schemaBytes"`
	// InstanceBytes 是待校验 XML 的字节数。
	InstanceBytes int `json:"instanceBytes"`
}

// Validate 做字段级校验。
func (r *XMLSchemaValidateRequest) Validate() error {
	if strings.TrimSpace(r.Schema) == "" {
		return tools.MissingField("schema")
	}
	if strings.TrimSpace(r.Instance) == "" {
		return tools.MissingField("instance")
	}
	if len(r.Schema) > maxXMLSchemaBytes {
		return toolerr.Newf(toolerr.CodeTooLarge, map[string]any{
			"field":    "schema",
			"maxBytes": maxXMLSchemaBytes,
		})
	}
	if len(r.Instance) > maxXMLSchemaInstanceBytes {
		return toolerr.Newf(toolerr.CodeTooLarge, map[string]any{
			"field":    "instance",
			"maxBytes": maxXMLSchemaInstanceBytes,
		})
	}
	switch r.Version {
	case "", XMLSchemaVersion10, XMLSchemaVersion11:
	default:
		return tools.InvalidField("version", XMLSchemaVersions(), r.Version)
	}
	if r.MaxErrors < 0 || r.MaxErrors > maxXMLSchemaMaxErrors {
		return tools.InvalidField("maxErrors",
			[]int{0, maxXMLSchemaMaxErrors}, r.MaxErrors)
	}
	return nil
}

// version 返回 XSD 版本；缺省为 1.0。
func (r *XMLSchemaValidateRequest) version() string {
	if r.Version == "" {
		return XMLSchemaVersion10
	}
	return r.Version
}

// maxErrors 返回错误条数上限；缺省为 50。
func (r *XMLSchemaValidateRequest) maxErrors() int {
	if r.MaxErrors == 0 {
		return defaultXMLSchemaMaxErrors
	}
	return r.MaxErrors
}

// XMLSchemaValidate 校验 XML 是否满足给定的 XSD 模式。
//
// 安全边界（这是本工具的关键约束）：
//
//   - **禁外部实体**：解析器默认拒绝 `DOCTYPE`，因此不会有 XXE；
//   - **禁远程与本地外部引用**：模式的 `xs:include` / `xs:import`
//     一律拒绝（模式解析器默认**关闭**解析器）；
//   - **限体积、深度与节点数**：超限返回受控错误；
//   - **不联网、不读本地文件**：全部计算在内存中完成。
func XMLSchemaValidate(ctx context.Context, req *XMLSchemaValidateRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	schema, err := loadXMLSchema(req.Schema, req.version())
	if err != nil {
		return tools.Result{}, err
	}

	doc, parseErr := xdm.ParseString(req.Instance, xdm.ParseOptions{
		TrackPositions: true,
		MaxBytes:       maxXMLSchemaInstanceBytes,
	})
	if parseErr != nil {
		return tools.Result{}, xmlMalformedError("instance", req.Instance, parseErr)
	}

	violations, count, truncated := collectXMLSchemaViolations(
		schema, doc, req.maxErrors(), ctx)

	return tools.Result{Data: XMLSchemaValidateResult{
		Valid:      len(violations) == 0 && count == 0,
		Version:    req.version(),
		Errors:     violations,
		ErrorCount: count,
		Truncated:  truncated,
		Stats: XMLSchemaStats{
			SchemaBytes:   len(req.Schema),
			InstanceBytes: len(req.Instance),
		},
	}}, nil
}

// loadXMLSchema 编译 XSD 模式。
//
// `xsd.Options` 的 `Resolver` **保持为 nil**：这会让模式里的
// `xs:include` / `xs:import` 变成硬错误，而不是被悄悄跳过 ——
// 否则一份缺了一半组件的模式会「校验通过」，那是危险的假阴性。
func loadXMLSchema(src, version string) (*xsd.Schema, error) {
	tree, err := xdm.ParseString(src, xdm.ParseOptions{
		TrackPositions: true,
		MaxBytes:       maxXMLSchemaBytes,
	})
	if err != nil {
		return nil, xmlMalformedError("schema", src, err)
	}

	opts := xsd.Options{
		ParseOptions: xdm.ParseOptions{TrackPositions: true},
		MaxDocuments: 1,
	}
	if version == XMLSchemaVersion11 {
		opts.Version = xsd.Version11
	}

	schema, err := xsd.Load(tree.Root, "", opts)
	if err != nil {
		return nil, tools.InvalidField("schema", "compilable XSD", err.Error())
	}
	return schema, nil
}

// collectXMLSchemaViolations 收集校验失败明细。
func collectXMLSchemaViolations(
	schema *xsd.Schema,
	doc *xdm.Tree,
	limit int,
	ctx context.Context,
) ([]XMLSchemaViolation, int, bool) {
	violations := make([]XMLSchemaViolation, 0, limit)

	err := schema.ValidateContext(ctx, doc.Root, xsd.ValidateOptions{
		MaxErrors: limit,
	})
	if err == nil {
		return violations, 0, false
	}

	// 上下文取消 / 超时：不是校验结论，直接向上抛。
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return violations, 0, false
	}

	var errs *xsd.ValidationErrors
	if !errors.As(err, &errs) {
		return violations, 1, false
	}

	count := len(errs.Errors)
	for _, e := range errs.Errors {
		if len(violations) >= limit {
			return violations, count, true
		}
		violations = append(violations, XMLSchemaViolation{
			Code:    e.Code,
			Message: e.Message,
			Path:    e.Path,
			Line:    e.Line,
			Column:  e.Column,
		})
	}
	return violations, count, false
}

// locateXMLSyntaxError 用标准库解析器给 XML 语法错误定位。
//
// XSD 引擎的解析错误不带行列，因此这里用标准库**再解析一次**
// 取得字节偏移，换算成行列。
//
// 标准库解析器只是**定位工具**：是否合法仍由 XSD 引擎判定，
// 标准库解析成功也不改变结论，只是没有位置可报。
func locateXMLSyntaxError(src string) (int, int) {
	dec := xml.NewDecoder(strings.NewReader(src))
	for {
		_, err := dec.Token()
		if err == nil {
			continue
		}
		if errors.Is(err, io.EOF) {
			return 0, 0
		}
		var se *xml.SyntaxError
		if errors.As(err, &se) {
			return positionOf(src, int(dec.InputOffset()))
		}
		return 0, 0
	}
}

// xmlMalformedError 构造 XML 不合法时的工具错误。
//
// 行列由标准库解析器**二次定位**得到；定位不到时省略这两个字段。
func xmlMalformedError(field, src string, cause error) error {
	line, column := locateXMLSyntaxError(src)
	params := map[string]any{
		"field": field,
	}
	if line > 0 {
		params["line"] = line
	}
	if column > 0 {
		params["column"] = column
	}
	return toolerr.Newf(toolerr.CodeInvalidXML, params)
}
