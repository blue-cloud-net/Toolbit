package formatting

import (
	"context"
	"strings"
	"testing"
)

const testXSD = `<?xml version="1.0"?>
<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
  <xs:element name="root">
    <xs:complexType>
      <xs:sequence>
        <xs:element name="item" type="xs:string" maxOccurs="unbounded"/>
      </xs:sequence>
      <xs:attribute name="version" type="xs:string" use="required"/>
    </xs:complexType>
  </xs:element>
</xs:schema>`

func TestXMLSchemaValidateAcceptsValidInstance(t *testing.T) {
	result, err := XMLSchemaValidate(context.Background(), &XMLSchemaValidateRequest{
		Schema:   testXSD,
		Instance: `<root version="1.0"><item>one</item><item>two</item></root>`,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := result.Data.(XMLSchemaValidateResult)
	if !out.Valid {
		t.Fatalf("expected valid, got %+v", out.Errors)
	}
	if out.Errors == nil {
		t.Fatal("errors must be an array, not null")
	}
	if len(out.Errors) != 0 {
		t.Fatalf("expected no violations, got %d", len(out.Errors))
	}
}

func TestXMLSchemaValidateReportsViolationWithPosition(t *testing.T) {
	result, err := XMLSchemaValidate(context.Background(), &XMLSchemaValidateRequest{
		Schema: testXSD,
		Instance: "<root version=\"1\">\n" +
			"  <item>one</item>\n" +
			"  <wrong/>\n" +
			"</root>",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := result.Data.(XMLSchemaValidateResult)
	if out.Valid {
		t.Fatal("expected invalid")
	}
	if out.ErrorCount == 0 || len(out.Errors) == 0 {
		t.Fatalf("expected violations, got %+v", out)
	}
	first := out.Errors[0]
	if first.Line == 0 {
		t.Fatalf("expected error line, got %+v", first)
	}
	if first.Code == "" {
		t.Fatalf("expected spec error code, got %+v", first)
	}
}

func TestXMLSchemaValidateRejectsMissingRequiredAttribute(t *testing.T) {
	result, err := XMLSchemaValidate(context.Background(), &XMLSchemaValidateRequest{
		Schema:   testXSD,
		Instance: `<root><item>one</item></root>`,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := result.Data.(XMLSchemaValidateResult)
	if out.Valid {
		t.Fatal("expected invalid: required attribute is missing")
	}
}

func TestXMLSchemaValidateRefusesExternalSchemaReference(t *testing.T) {
	// 模式引用外部文档必须**报错**，而不是被悄悄跳过。
	schema := `<?xml version="1.0"?>
<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
  <xs:include schemaLocation="https://example.com/remote.xsd"/>
</xs:schema>`
	_, err := XMLSchemaValidate(context.Background(), &XMLSchemaValidateRequest{
		Schema:   schema,
		Instance: `<root/>`,
	})
	if err == nil {
		t.Fatal("expected external reference to be refused")
	}
}

func TestXMLSchemaValidateRefusesLocalFileReference(t *testing.T) {
	// 模式引用本地文件也必须报错：不能读服务端文件。
	schema := `<?xml version="1.0"?>
<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
  <xs:include schemaLocation="/etc/passwd"/>
</xs:schema>`
	_, err := XMLSchemaValidate(context.Background(), &XMLSchemaValidateRequest{
		Schema:   schema,
		Instance: `<root/>`,
	})
	if err == nil {
		t.Fatal("expected local file reference to be refused")
	}
}

func TestXMLSchemaValidateRefusesDOCTYPE(t *testing.T) {
	// DOCTYPE 是 XXE 的入口：默认拒绝。
	instance := `<!DOCTYPE root [<!ENTITY xxe SYSTEM "file:///etc/passwd">]>
<root version="1">&xxe;</root>`
	_, err := XMLSchemaValidate(context.Background(), &XMLSchemaValidateRequest{
		Schema:   testXSD,
		Instance: instance,
	})
	if err == nil {
		t.Fatal("expected DOCTYPE to be refused")
	}
}

func TestXMLSchemaValidateRejectsMalformedInstance(t *testing.T) {
	_, err := XMLSchemaValidate(context.Background(), &XMLSchemaValidateRequest{
		Schema:   testXSD,
		Instance: `<root version="1"><item></root>`,
	})
	if err == nil {
		t.Fatal("expected malformed instance to be rejected")
	}
}

func TestXMLSchemaValidateRejectsMalformedSchema(t *testing.T) {
	_, err := XMLSchemaValidate(context.Background(), &XMLSchemaValidateRequest{
		Schema:   `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">`,
		Instance: `<root/>`,
	})
	if err == nil {
		t.Fatal("expected malformed schema to be rejected")
	}
}

func TestXMLSchemaValidateRejectsOversizedSchema(t *testing.T) {
	big := strings.Repeat(" ", maxXMLSchemaBytes+1)
	_, err := XMLSchemaValidate(context.Background(), &XMLSchemaValidateRequest{
		Schema:   big,
		Instance: `<root/>`,
	})
	if err == nil {
		t.Fatal("expected oversized schema to be rejected")
	}
}

func TestXMLSchemaValidateRejectsOversizedInstance(t *testing.T) {
	big := strings.Repeat(" ", maxXMLSchemaInstanceBytes+1)
	_, err := XMLSchemaValidate(context.Background(), &XMLSchemaValidateRequest{
		Schema:   testXSD,
		Instance: big,
	})
	if err == nil {
		t.Fatal("expected oversized instance to be rejected")
	}
}

func TestXMLSchemaValidateRequiresBothInputs(t *testing.T) {
	if _, err := XMLSchemaValidate(context.Background(), &XMLSchemaValidateRequest{
		Instance: `<root/>`,
	}); err == nil {
		t.Fatal("expected missing schema error")
	}
	if _, err := XMLSchemaValidate(context.Background(), &XMLSchemaValidateRequest{
		Schema: testXSD,
	}); err == nil {
		t.Fatal("expected missing instance error")
	}
}

func TestXMLSchemaValidateRejectsUnknownVersion(t *testing.T) {
	_, err := XMLSchemaValidate(context.Background(), &XMLSchemaValidateRequest{
		Schema:   testXSD,
		Instance: `<root/>`,
		Version:  "2.0",
	})
	if err == nil {
		t.Fatal("expected unknown version to be rejected")
	}
}

func TestXMLSchemaValidateTruncatesDetails(t *testing.T) {
	result, err := XMLSchemaValidate(context.Background(), &XMLSchemaValidateRequest{
		Schema:    testXSD,
		Instance:  `<root><item>a</item><item>b</item></root>`,
		MaxErrors: 1,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := result.Data.(XMLSchemaValidateResult)
	if len(out.Errors) > 1 {
		t.Fatalf("details not truncated: %d", len(out.Errors))
	}
}
