package formatting

import (
	"strings"
	"testing"
)

func TestJSFormatObfuscateRenamesLocalIdentifiers(t *testing.T) {
	src := `function greetUser(userName) {
  var greeting = "Hello, " + userName;
  console.log(greeting);
}`
	req := &JSFormatRequest{
		Input:  TextInput{Data: src},
		Action: ActionObfuscate,
	}
	res, err := JSFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Valid {
		t.Fatalf("expected valid, got %+v", res.Error)
	}
	// 局部标识符被重命名。
	if strings.Contains(res.Output, "userName") || strings.Contains(res.Output, "greeting") {
		t.Fatalf("local identifier not renamed: %q", res.Output)
	}
	// 顶层标识符默认保留：模块语义要求顶层名字可见。
	if !strings.Contains(res.Output, "greetUser") {
		t.Fatalf("top-level name should be kept: %q", res.Output)
	}
	if !strings.Contains(res.Output, "Hello, ") {
		t.Fatalf("string literal not preserved: %q", res.Output)
	}
}

func TestJSFormatObfuscateIIFERenamesTopLevel(t *testing.T) {
	yes := true
	src := `function greetUser(userName) { return userName; }`
	req := &JSFormatRequest{
		Input:  TextInput{Data: src},
		Action: ActionObfuscate,
		IIFE:   &yes,
	}
	res, err := JSFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(res.Output, "greetUser") {
		t.Fatalf("top-level identifier not renamed in IIFE mode: %q", res.Output)
	}
}

func TestJSFormatObfuscateKeepsNamesWhenAsked(t *testing.T) {
	yes := true
	src := `function greetUser(userName) { return userName; }`
	req := &JSFormatRequest{
		Input:     TextInput{Data: src},
		Action:    ActionObfuscate,
		KeepNames: &yes,
	}
	res, err := JSFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(res.Output, "greetUser") {
		t.Fatalf("name should be kept: %q", res.Output)
	}
}

func TestJSFormatMinifyKeepsIdentifiers(t *testing.T) {
	// minify **不**重命名标识符：与 obfuscate 的区别必须保持。
	src := `function greetUser(userName) { var greeting = userName; return greeting; }`
	req := &JSFormatRequest{
		Input:  TextInput{Data: src},
		Action: ActionMinify,
	}
	res, err := JSFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(res.Output, "greetUser") {
		t.Fatalf("minify must keep identifiers: %q", res.Output)
	}
}

func TestJSFormatObfuscateRejectsInvalidSyntax(t *testing.T) {
	req := &JSFormatRequest{
		Input:  TextInput{Data: "function ( { "},
		Action: ActionObfuscate,
	}
	res, err := JSFormat(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Valid {
		t.Fatal("expected invalid")
	}
	if res.Error == nil {
		t.Fatal("expected error detail")
	}
}

func TestJSFormatRejectsObfuscateOnOtherTools(t *testing.T) {
	// obfuscate 只对 js-format 生效。
	req := &JSONFormatRequest{
		Input:  TextInput{Data: "{}"},
		Action: ActionObfuscate,
	}
	if _, err := JSONFormat(req); err == nil {
		t.Fatal("expected obfuscate to be rejected by json-format")
	}
}
