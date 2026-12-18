package cppbindings

import (
	"bytes"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestNativeMemberTemplateCatalog(t *testing.T) {
	d := nativeSample()
	read := &d.Libraries[0].Functions[1]
	read.Contract.TemplateSpecialization = []kir.ForeignTemplateArgument{{Kind: "type", Type: kir.TypeI64}, {Kind: "constant", Type: kir.TypeBool, Value: "true"}}
	d.Libraries[0].Functions[2].Contract.TemplateArguments = []kir.Type{kir.TypeI64}
	c, err := decodeDoc(t, d)
	if err != nil {
		t.Fatal(err)
	}
	p, err := c.Prelude()
	if err != nil || !bytes.Contains(p, []byte("templateSpecialization")) || !bytes.Contains(p, []byte("templateArguments")) {
		t.Fatal("member template prelude lost", err)
	}
	imports := []Import{{Library: "native", Names: []Selection{{Name: "Read", Alias: "ReadValue"}}}}
	first, err := c.Resolve(imports, nil)
	if err != nil {
		t.Fatal(err)
	}
	first[0].ForeignCPP.TemplateSpecialization[1].Value = "false"
	second, err := c.Resolve(imports, nil)
	if err != nil || second[0].ForeignCPP.TemplateSpecialization[1].Value != "true" {
		t.Fatal("member contract aliases share mutable metadata", err)
	}
}
