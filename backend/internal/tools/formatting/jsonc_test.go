package formatting

import (
	"strings"
	"testing"
)

func TestJSONFormatJSONCStripsComments(t *testing.T) {
	req := &JSONFormatRequest{
		Input:   TextInput{Data: "{\n  // 注释\n  \"a\": 1 /* 行内 */\n}"},
		Action:  ActionFormat,
		Dialect: JSONDialectJSONC,
	}
	res, err := JSONFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Valid {
		t.Fatalf("expected valid, got %+v", res.Error)
	}
	if strings.Contains(res.Output, "注释") || strings.Contains(res.Output, "行内") {
		t.Fatalf("comments should be stripped: %q", res.Output)
	}
	if !strings.Contains(res.Output, `"a": 1`) {
		t.Fatalf("unexpected output: %q", res.Output)
	}
}

func TestJSONFormatJSONCAllowsTrailingComma(t *testing.T) {
	req := &JSONFormatRequest{
		Input:   TextInput{Data: "{\"a\": 1, \"b\": 2,}"},
		Action:  ActionFormat,
		Dialect: JSONDialectJSONC,
	}
	res, err := JSONFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Valid {
		t.Fatalf("expected valid, got %+v", res.Error)
	}
	if !strings.Contains(res.Output, `"b": 2`) {
		t.Fatalf("unexpected output: %q", res.Output)
	}
}

func TestJSONFormatJSONCKeepsKeyOrder(t *testing.T) {
	req := &JSONFormatRequest{
		Input:   TextInput{Data: "{\"b\": 1, \"a\": 2}"},
		Action:  ActionFormat,
		Dialect: JSONDialectJSONC,
	}
	res, err := JSONFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "{\n  \"b\": 1,\n  \"a\": 2\n}"
	if res.Output != want {
		t.Fatalf("got %q want %q", res.Output, want)
	}
}

func TestJSONFormatJSONCRejectsDuplicateKeys(t *testing.T) {
	req := &JSONFormatRequest{
		Input:   TextInput{Data: "{\"a\": 1, \"a\": 2}"},
		Action:  ActionFormat,
		Dialect: JSONDialectJSONC,
	}
	res, err := JSONFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Valid {
		t.Fatal("expected duplicate key to be rejected")
	}
}

func TestJSONFormatJSONCKeepsCommentLikeStrings(t *testing.T) {
	// 字符串里的 `//` 不是注释，必须原样保留。
	req := &JSONFormatRequest{
		Input:   TextInput{Data: "{\"url\": \"http://example.com/x\"}"},
		Action:  ActionFormat,
		Dialect: JSONDialectJSONC,
	}
	res, err := JSONFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Valid {
		t.Fatalf("expected valid, got %+v", res.Error)
	}
	if !strings.Contains(res.Output, "http://example.com/x") {
		t.Fatalf("string content not preserved: %q", res.Output)
	}
}

func TestJSONFormatStandardJSONRejectsComments(t *testing.T) {
	// 标准 JSON 不接受注释：这是与 JSONC 的区别。
	req := &JSONFormatRequest{
		Input:  TextInput{Data: "{// c\n\"a\":1}"},
		Action: ActionFormat,
	}
	res, err := JSONFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Valid {
		t.Fatal("expected standard JSON to reject comments")
	}
}

func TestJSONFormatRejectsUnknownDialect(t *testing.T) {
	req := &JSONFormatRequest{
		Input:   TextInput{Data: "{}"},
		Action:  ActionFormat,
		Dialect: "json5",
	}
	if _, err := JSONFormat(req); err == nil {
		t.Fatal("expected field validation error")
	}
}

func TestStripJSONCPreservesLength(t *testing.T) {
	// 等长是错误位置能对上原文的前提。
	src := "{// 注释\n\"a\":1,}"
	out, err := stripJSONC(src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != len(src) {
		t.Fatalf("length changed: %d -> %d", len(src), len(out))
	}
}
