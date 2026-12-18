package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCLinkageCatalog(t *testing.T) {
	d := sample()
	f := &d.Libraries[0].Functions[0]
	f.Result = kir.TypeU32
	f.Contract.Header = "matrix.h"
	f.Contract.Symbol = "matrix_sum"
	f.Contract.LanguageLinkage = "c"
	f.Contract.ParameterPassing = []string{"const-buffer", "value"}
	c, err := decodeDoc(t, d)
	if err != nil {
		t.Fatal(err)
	}
	prelude, err := c.Prelude()
	if err != nil || !strings.Contains(string(prelude), "languageLinkage") {
		t.Fatal("missing C linkage transport", err)
	}
	imports := []Import{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "Sum"}}}}
	first, err := c.Resolve(imports, nil)
	if err != nil {
		t.Fatal(err)
	}
	if first[0].ForeignCPP.LanguageLinkage != "c" {
		t.Fatal("lost C linkage")
	}
	first[0].ForeignCPP.LanguageLinkage = "cpp"
	again, err := c.Resolve(imports, nil)
	if err != nil || again[0].ForeignCPP.LanguageLinkage != "c" {
		t.Fatal("resolution mutated catalog", err)
	}
	f.Contract.TemplateArguments = []kir.Type{kir.TypeU32}
	if _, err := decodeDoc(t, d); err == nil {
		t.Fatal("C template accepted")
	}
}
