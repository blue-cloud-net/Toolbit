package data

import (
	"errors"
	"strings"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// assertJSONSchemaCode 断言错误码。
func assertJSONSchemaCode(t *testing.T, err error, code toolerr.Code) {
	t.Helper()
	if err == nil {
		t.Fatalf("期望错误 %s，实际为 nil", code)
	}
	var toolErr *toolerr.Error
	if !errors.As(err, &toolErr) {
		t.Fatalf("期望 *toolerr.Error，实际为 %T", err)
	}
	if toolErr.Code != code {
		t.Errorf("错误码 = %s，期望 %s", toolErr.Code, code)
	}
}

// TestJSONSchemaValidatePass 断言合法实例通过校验。
func TestJSONSchemaValidatePass(t *testing.T) {
	result, err := JSONSchemaValidate(t.Context(), &JSONSchemaValidateRequest{
		Schema:   `{"type":"object","properties":{"name":{"type":"string","minLength":2}},"required":["name"]}`,
		Instance: `{"name":"toolbit"}`,
	})
	if err != nil {
		t.Fatalf("校验失败：%v", err)
	}
	data := result.Data.(JSONSchemaValidateResult)
	if !data.Valid {
		t.Errorf("校验应通过，实际错误 %v", data.Errors)
	}
	if len(data.Errors) != 0 {
		t.Errorf("错误数 = %d，期望 0", len(data.Errors))
	}
	if data.ErrorCount != 0 {
		t.Errorf("违规总数 = %d，期望 0", data.ErrorCount)
	}
	if data.Dialect != "draft/2020-12" {
		t.Errorf("方言 = %q，期望 draft/2020-12", data.Dialect)
	}
	if data.DialectSource != "default" {
		t.Errorf("方言来源 = %q，期望 default", data.DialectSource)
	}
}

// TestJSONSchemaValidateTypeMismatch 断言类型不符时给出位置与关键字。
func TestJSONSchemaValidateTypeMismatch(t *testing.T) {
	result, err := JSONSchemaValidate(t.Context(), &JSONSchemaValidateRequest{
		Schema:   `{"type":"object","properties":{"name":{"type":"string"}}}`,
		Instance: `{"name":123}`,
	})
	if err != nil {
		t.Fatalf("校验失败：%v", err)
	}
	data := result.Data.(JSONSchemaValidateResult)
	if data.Valid {
		t.Fatal("类型不符时 valid 应为 false")
	}
	if len(data.Errors) != 1 {
		t.Fatalf("错误数 = %d，期望 1：%v", len(data.Errors), data.Errors)
	}
	v := data.Errors[0]
	if v.Keyword != "type" {
		t.Errorf("关键字 = %q，期望 type", v.Keyword)
	}
	if v.InstancePath != "/name" {
		t.Errorf("实例路径 = %q，期望 /name", v.InstancePath)
	}
	if v.SchemaPath != "/properties/name" {
		t.Errorf("Schema 路径 = %q，期望 /properties/name", v.SchemaPath)
	}
	// 不得回显实例里的字面量。
	if actual, ok := v.Params["actual"].(string); ok && strings.Contains(actual, "123") {
		t.Error("参数不应包含实例字面量")
	}
	expected, ok := v.Params["expected"].([]string)
	if !ok || len(expected) != 1 || expected[0] != "string" {
		t.Errorf("期望类型 = %v，期望 [string]", v.Params["expected"])
	}
}

// TestJSONSchemaValidateRequired 断言缺少必填字段时列出缺失属性。
func TestJSONSchemaValidateRequired(t *testing.T) {
	result, err := JSONSchemaValidate(t.Context(), &JSONSchemaValidateRequest{
		Schema:   `{"type":"object","required":["name","id"]}`,
		Instance: `{}`,
	})
	if err != nil {
		t.Fatalf("校验失败：%v", err)
	}
	data := result.Data.(JSONSchemaValidateResult)
	if data.Valid {
		t.Fatal("缺字段时 valid 应为 false")
	}
	if len(data.Errors) != 1 {
		t.Fatalf("错误数 = %d，期望 1", len(data.Errors))
	}
	missing, ok := data.Errors[0].Params["missing"].([]string)
	if !ok || len(missing) != 2 {
		t.Errorf("缺失属性 = %v，期望 2 项", data.Errors[0].Params["missing"])
	}
}

// TestJSONSchemaValidateDraftOverride 断言 $schema 决定方言。
func TestJSONSchemaValidateDraftOverride(t *testing.T) {
	result, err := JSONSchemaValidate(t.Context(), &JSONSchemaValidateRequest{
		Schema:   `{"$schema":"http://json-schema.org/draft-07/schema#","type":"string"}`,
		Instance: `"x"`,
	})
	if err != nil {
		t.Fatalf("校验失败：%v", err)
	}
	data := result.Data.(JSONSchemaValidateResult)
	if data.Dialect != "draft-07" {
		t.Errorf("方言 = %q，期望 draft-07", data.Dialect)
	}
	if data.DialectSource != "$schema" {
		t.Errorf("方言来源 = %q，期望 $schema", data.DialectSource)
	}
}

// TestJSONSchemaValidateRequestedDraft 断言请求方言覆盖缺省值。
func TestJSONSchemaValidateRequestedDraft(t *testing.T) {
	result, err := JSONSchemaValidate(t.Context(), &JSONSchemaValidateRequest{
		Schema:   `{"type":"string"}`,
		Instance: `"x"`,
		Draft:    JSONSchemaDraft7,
	})
	if err != nil {
		t.Fatalf("校验失败：%v", err)
	}
	data := result.Data.(JSONSchemaValidateResult)
	if data.Dialect != "draft-07" {
		t.Errorf("方言 = %q，期望 draft-07", data.Dialect)
	}
	if data.RequestedDraft != JSONSchemaDraft7 {
		t.Errorf("请求方言 = %q，期望 %s", data.RequestedDraft, JSONSchemaDraft7)
	}
}

// TestJSONSchemaValidateRejectsExternalRef 断言外部引用被拒绝。
func TestJSONSchemaValidateRejectsExternalRef(t *testing.T) {
	_, err := JSONSchemaValidate(t.Context(), &JSONSchemaValidateRequest{
		Schema:   `{"$ref":"https://example.com/schema.json"}`,
		Instance: `{}`,
	})
	assertJSONSchemaCode(t, err, toolerr.CodeInvalidField)
	var toolErr *toolerr.Error
	errors.As(err, &toolErr)
	if toolErr.Params["reason"] != "external-reference-not-allowed" {
		t.Errorf("原因 = %v，期望 external-reference-not-allowed", toolErr.Params["reason"])
	}
}

// TestJSONSchemaValidateRejectsUnknownDraft 断言未知方言被拒绝。
func TestJSONSchemaValidateRejectsUnknownDraft(t *testing.T) {
	_, err := JSONSchemaValidate(t.Context(), &JSONSchemaValidateRequest{
		Schema:   `{"$schema":"https://example.com/unknown-draft/schema"}`,
		Instance: `{}`,
	})
	assertJSONSchemaCode(t, err, toolerr.CodeUnsupportedVersion)
}

// TestJSONSchemaValidateRejectsInvalidDraft 断言请求里的未知方言被拒绝。
func TestJSONSchemaValidateRejectsInvalidDraft(t *testing.T) {
	_, err := JSONSchemaValidate(t.Context(), &JSONSchemaValidateRequest{
		Schema:   `{}`,
		Instance: `{}`,
		Draft:    "draft-03",
	})
	assertJSONSchemaCode(t, err, toolerr.CodeInvalidField)
}

// TestJSONSchemaValidateRejectsInvalidJSON 断言非法 JSON 被拒绝。
func TestJSONSchemaValidateRejectsInvalidJSON(t *testing.T) {
	_, err := JSONSchemaValidate(t.Context(), &JSONSchemaValidateRequest{
		Schema:   `{"type":`,
		Instance: `{}`,
	})
	assertJSONSchemaCode(t, err, toolerr.CodeInvalidJSON)

	_, err = JSONSchemaValidate(t.Context(), &JSONSchemaValidateRequest{
		Schema:   `{}`,
		Instance: `{"a":`,
	})
	assertJSONSchemaCode(t, err, toolerr.CodeInvalidJSON)
}

// TestJSONSchemaValidateMissingFields 断言必填字段缺失时报错。
func TestJSONSchemaValidateMissingFields(t *testing.T) {
	_, err := JSONSchemaValidate(t.Context(), &JSONSchemaValidateRequest{Instance: `{}`})
	assertJSONSchemaCode(t, err, toolerr.CodeMissingField)

	_, err = JSONSchemaValidate(t.Context(), &JSONSchemaValidateRequest{Schema: `{}`})
	assertJSONSchemaCode(t, err, toolerr.CodeMissingField)
}

// TestJSONSchemaValidateTooLarge 断言超限输入被拒绝。
func TestJSONSchemaValidateTooLarge(t *testing.T) {
	big := strings.Repeat("a", maxJSONSchemaBytes+1)
	_, err := JSONSchemaValidate(t.Context(), &JSONSchemaValidateRequest{
		Schema:   big,
		Instance: `{}`,
	})
	assertJSONSchemaCode(t, err, toolerr.CodeTooLarge)
}

// TestJSONSchemaValidateTruncatesErrors 断言错误明细被上限截断。
func TestJSONSchemaValidateTruncatesErrors(t *testing.T) {
	result, err := JSONSchemaValidate(t.Context(), &JSONSchemaValidateRequest{
		Schema: `{"type":"object","properties":{"a":{"type":"string"},` +
			`"b":{"type":"string"},"c":{"type":"string"}}}`,
		Instance:  `{"a":1,"b":2,"c":3}`,
		MaxErrors: 1,
	})
	if err != nil {
		t.Fatalf("校验失败：%v", err)
	}
	data := result.Data.(JSONSchemaValidateResult)
	if len(data.Errors) != 1 {
		t.Errorf("明细数 = %d，期望 1", len(data.Errors))
	}
	if !data.Truncated {
		t.Error("应标记 truncated")
	}
	if data.ErrorCount <= 1 {
		t.Errorf("违规总数 = %d，期望大于 1", data.ErrorCount)
	}
}

// TestJSONSchemaValidateFormatAssertion 断言 format 断言可按需启用。
func TestJSONSchemaValidateFormatAssertion(t *testing.T) {
	req := &JSONSchemaValidateRequest{
		Schema:   `{"type":"string","format":"email"}`,
		Instance: `"not-an-email"`,
		Draft:    JSONSchemaDraft2020,
	}
	result, err := JSONSchemaValidate(t.Context(), req)
	if err != nil {
		t.Fatalf("校验失败：%v", err)
	}
	data := result.Data.(JSONSchemaValidateResult)
	if !data.Valid {
		t.Error("2020-12 默认不断言 format，应通过")
	}

	req.AssertFormat = true
	result, err = JSONSchemaValidate(t.Context(), req)
	if err != nil {
		t.Fatalf("校验失败：%v", err)
	}
	data = result.Data.(JSONSchemaValidateResult)
	if data.Valid {
		t.Error("启用 format 断言后应失败")
	}
	if len(data.Errors) != 1 || data.Errors[0].Keyword != "format" {
		t.Errorf("错误 = %v，期望一条 format", data.Errors)
	}
}
