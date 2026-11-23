package spike

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/knroy/go-xml/v2/xdm"
	"github.com/knroy/go-xml/v2/xsd"
)

const schemaSrc = `<?xml version="1.0"?>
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

// denyAllResolver 拒绝一切外部 schema 文档。
type denyAllResolver struct {
	misses []string
}

func (r *denyAllResolver) Resolve(namespace, location, base string) (io.ReadCloser, string, error) {
	r.misses = append(r.misses, location)
	return nil, "", fmt.Errorf("external schema reference refused: %s", location)
}

func loadSchema(t *testing.T, res xsd.Resolver) *xsd.Schema {
	t.Helper()
	tree, err := xdm.ParseString(schemaSrc, xdm.ParseOptions{TrackPositions: true})
	if err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	schema, err := xsd.Load(tree.Root, "", xsd.Options{})
	if err != nil {
		t.Fatalf("load schema: %v", err)
	}
	return schema
}

func TestSpikeValid(t *testing.T) {
	schema := loadSchema(t, &denyAllResolver{})
	doc, err := xdm.ParseString(`<root version="1.0"><item>one</item></root>`,
		xdm.ParseOptions{TrackPositions: true})
	if err != nil {
		t.Fatalf("parse doc: %v", err)
	}
	if err := schema.ValidateContext(context.Background(), doc.Root, xsd.ValidateOptions{}); err != nil {
		t.Fatalf("expected valid, got %v", err)
	}
}

func TestSpikeInvalid(t *testing.T) {
	schema := loadSchema(t, &denyAllResolver{})
	src := "<root>\n  <item>one</item>\n</root>"
	doc, err := xdm.ParseString(src, xdm.ParseOptions{TrackPositions: true})
	if err != nil {
		t.Fatalf("parse doc: %v", err)
	}
	err = schema.ValidateContext(context.Background(), doc.Root, xsd.ValidateOptions{})
	if err == nil {
		t.Fatal("expected validation error")
	}
	var errs *xsd.ValidationErrors
	if !errors.As(err, &errs) {
		t.Fatalf("want ValidationErrors, got %T: %v", err, err)
	}
	for _, e := range errs.Errors {
		fmt.Printf("code=%q msg=%q path=%q line=%d col=%d\n", e.Code, e.Message, e.Path, e.Line, e.Column)
	}
}

func TestSpikeDOCTYPERefused(t *testing.T) {
	_, err := xdm.ParseString(`<!DOCTYPE r [<!ENTITY x "boom">]><r>&x;</r>`,
		xdm.ParseOptions{})
	if err == nil {
		t.Fatal("expected DOCTYPE to be refused")
	}
	fmt.Printf("doctype refused: %v\n", err)
}

func TestSpikeRemoteRefRefused(t *testing.T) {
	src := `<?xml version="1.0"?>
<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
  <xs:include schemaLocation="https://example.com/remote.xsd"/>
</xs:schema>`
	tree, err := xdm.ParseString(src, xdm.ParseOptions{})
	if err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	res := &denyAllResolver{}
	_, err = xsd.Load(tree.Root, "", xsd.Options{})
	if err == nil {
		t.Fatal("expected remote include to be refused")
	}
	fmt.Printf("remote include refused: %v\n", err)
	_ = res
}

func TestSpikeLocalIncludeRefused(t *testing.T) {
	src := `<?xml version="1.0"?>
<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
  <xs:include schemaLocation="/etc/passwd"/>
</xs:schema>`
	tree, err := xdm.ParseString(src, xdm.ParseOptions{})
	if err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	res := &denyAllResolver{}
	_, err = xsd.Load(tree.Root, "", xsd.Options{})
	if err == nil {
		t.Fatal("expected local include to be refused")
	}
	fmt.Printf("local include refused: %v\n", err)
	_ = res
}

func TestSpikeBadInstanceSyntax(t *testing.T) {
	_, err := xdm.ParseString("<root>\n  <item></root>", xdm.ParseOptions{})
	if err == nil {
		t.Fatal("expected parse error")
	}
	fmt.Printf("syntax error: %v\n", err)
}

func TestSpikeDeepNesting(t *testing.T) {
	deep := strings.Repeat("<a>", 5000) + strings.Repeat("</a>", 5000)
	_, err := xdm.ParseString(deep, xdm.ParseOptions{MaxDepth: 100})
	if err == nil {
		t.Fatal("expected depth limit error")
	}
	fmt.Printf("depth refused: %v\n", err)
}

func TestSpikeValidationLineColumn(t *testing.T) {
	schema := loadSchema(t, &denyAllResolver{})
	src := "<root version=\"1\">\n  <item>one</item>\n  <wrong/>\n</root>"
	doc, err := xdm.ParseString(src, xdm.ParseOptions{TrackPositions: true})
	if err != nil {
		t.Fatalf("parse doc: %v", err)
	}
	err = schema.ValidateContext(context.Background(), doc.Root, xsd.ValidateOptions{})
	if err == nil {
		t.Fatal("expected validation error")
	}
	var errs *xsd.ValidationErrors
	if errors.As(err, &errs) {
		for _, e := range errs.Errors {
			fmt.Printf("code=%q msg=%q path=%q line=%d col=%d\n", e.Code, e.Message, e.Path, e.Line, e.Column)
		}
	}
}
