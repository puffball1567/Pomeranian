package cppbindings

import (
	"bytes"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestNestedFixedArrayPreludeUsesOuterExtentFirst(t *testing.T) {
	matrix := kir.ArrayType(2, kir.ArrayType(3, kir.TypeU16))
	got, err := sourceType(matrix)
	if err != nil || got != "uint16[2][3]" {
		t.Fatalf("nested array prelude = %q, %v", got, err)
	}
}

func TestPrelude(t *testing.T) {
	d := sample()
	d.Libraries[0].Functions[0].Contract.TrustReason = "Reviewed \"quoted\" reason\n注釈"
	c, e := decodeDoc(t, d)
	if e != nil {
		t.Fatal(e)
	}
	first, e := c.Prelude()
	if e != nil {
		t.Fatal(e)
	}
	second, e := c.Prelude()
	if e != nil || !bytes.Equal(first, second) || !bytes.Contains(first, []byte("function Change(p0:uint32[4],p1:uint32):uint32[4];")) {
		t.Fatal("unstable/missing signature")
	}
	if strings.Count(string(first), "\n") != 1 {
		t.Fatal("contract escaped transport string")
	}
	var missing *Catalog
	if _, e = missing.Prelude(); e == nil {
		t.Fatal("missing catalog accepted")
	}
	for _, typ := range []kir.Type{kir.TypeBool, kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64, kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64, kir.TypeVoid, kir.ArrayType(2, kir.ArrayType(3, kir.TypeU8))} {
		if _, e = sourceType(typ); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = sourceType(kir.Type("invalid")); e == nil {
		t.Fatal("unsupported source type")
	}
}

func TestStringViewPrelude(t *testing.T) {
	d := sample()
	f := &d.Libraries[0].Functions[0]
	f.Parameters[0].Type = kir.TypeString
	f.Contract.ParameterPassing[0] = "string-view"
	c, e := decodeDoc(t, d)
	if e != nil {
		t.Fatal(e)
	}
	data, e := c.Prelude()
	if e != nil || !bytes.Contains(data, []byte("p0:string")) {
		t.Fatalf("missing string-view source signature: %v", e)
	}
}

func TestStringResultPrelude(t *testing.T) {
	d := sample()
	f := &d.Libraries[0].Functions[0]
	f.Result = kir.TypeString
	f.Contract.ResultPassing = "string-value"
	c, err := decodeDoc(t, d)
	if err != nil {
		t.Fatal(err)
	}
	data, err := c.Prelude()
	if err != nil || !bytes.Contains(data, []byte("):string;")) || !bytes.Contains(data, []byte("string-value")) {
		t.Fatalf("missing string result source contract: %v", err)
	}
	f.Contract.ResultPassing = ""
	if _, err := decodeDoc(t, d); err == nil {
		t.Fatal("implicit string result accepted")
	}
}

func TestStringParameterPrelude(t *testing.T) {
	for _, mode := range []string{"string-value", "string-const-ref"} {
		d := sample()
		f := &d.Libraries[0].Functions[0]
		f.Parameters[0].Type = kir.TypeString
		f.Contract.ParameterPassing[0] = mode
		f.Contract.NoEscape = mode != "string-value"
		c, err := decodeDoc(t, d)
		if err != nil {
			t.Fatal(err)
		}
		data, err := c.Prelude()
		if err != nil || !bytes.Contains(data, []byte("p0:string")) || !bytes.Contains(data, []byte(mode)) {
			t.Fatalf("missing string parameter contract: %v", err)
		}
	}
}

func TestTemplatePreludeAndIsolation(t *testing.T) {
	d := sample()
	d.Libraries[0].Functions[0].Contract.TemplateArguments = []kir.Type{kir.TypeU32}
	c, err := decodeDoc(t, d)
	if err != nil {
		t.Fatal(err)
	}
	prelude, err := c.Prelude()
	if err != nil || !bytes.Contains(prelude, []byte("templateArguments")) {
		t.Fatalf("missing template contract: %v", err)
	}
	imports := []Import{{Library: d.Libraries[0].Name, Names: []Selection{{Name: d.Libraries[0].Functions[0].Name}}}}
	first, err := c.Resolve(imports, nil)
	if err != nil {
		t.Fatal(err)
	}
	first[0].ForeignCPP.TemplateArguments[0] = kir.TypeBool
	second, err := c.Resolve(imports, nil)
	if err != nil || second[0].ForeignCPP.TemplateArguments[0] != kir.TypeU32 {
		t.Fatal("template argument aliasing")
	}
}

func TestTemplateConstantPreludeAndIsolation(t *testing.T) {
	d := sample()
	d.Libraries[0].Functions[0].Contract.TemplateSpecialization = []kir.ForeignTemplateArgument{{Kind: "constant", Type: kir.TypeU64, Value: "4"}}
	c, err := decodeDoc(t, d)
	if err != nil {
		t.Fatal(err)
	}
	prelude, err := c.Prelude()
	if err != nil || !bytes.Contains(prelude, []byte("templateSpecialization")) {
		t.Fatalf("missing specialization: %v", err)
	}
	imports := []Import{{Library: d.Libraries[0].Name, Names: []Selection{{Name: d.Libraries[0].Functions[0].Name}}}}
	first, err := c.Resolve(imports, nil)
	if err != nil {
		t.Fatal(err)
	}
	first[0].ForeignCPP.TemplateSpecialization[0].Value = "5"
	second, err := c.Resolve(imports, nil)
	if err != nil || second[0].ForeignCPP.TemplateSpecialization[0].Value != "4" {
		t.Fatal("specialization aliasing")
	}
	d.Libraries[0].Functions[0].Contract.TemplateSpecialization[0].Value = "-1"
	if _, err := decodeDoc(t, d); err == nil {
		t.Fatal("invalid unused specialization accepted")
	}
}
