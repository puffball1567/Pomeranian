package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestBooleanCatalog(t *testing.T) {
	for _, mode := range []string{"inout-value-status", "inout-buffer-status", "inout-buffer-uncounted-status", "inout-ref-status", "inout-array-ref-status", "inout-span-status", "inout-span-fixed-status", "out-value-status", "out-buffer-status"} {
		d := sample()
		f := &d.Libraries[0].Functions[0]
		value := kir.TypeBool
		if strings.Contains(mode, "buffer") || strings.Contains(mode, "array") || strings.Contains(mode, "span") {
			value = kir.ArrayType(3, kir.TypeBool)
		}
		f.Parameters = []kir.Value{{Name: "input", Type: value}, {Name: "code", Type: kir.TypeBool}}
		if strings.HasPrefix(mode, "out-") {
			f.Parameters = []kir.Value{{Name: "code", Type: kir.TypeBool}}
		}
		f.Result = kir.RecordType([]kir.RecordField{{Name: "status", Type: kir.TypeBool}, {Name: "value", Type: value}})
		f.Contract.ResultPassing = mode
		f.Contract.NoEscape = true
		f.Contract.ParameterPassing = nil
		catalog, err := decodeDoc(t, d)
		if err != nil {
			t.Fatal(err)
		}
		prelude, err := catalog.Prelude()
		if err != nil || !strings.Contains(string(prelude), mode) {
			t.Fatal("Boolean prelude", err)
		}
		imports := []Import{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "Try"}}}}
		first, err := catalog.Resolve(imports, nil)
		if err != nil {
			t.Fatal(err)
		}
		first[0].ForeignCPP.ResultPassing = "out-value"
		first[0].Result = kir.TypeU8
		second, err := catalog.Resolve(imports, nil)
		if err != nil || second[0].ForeignCPP.ResultPassing != mode || second[0].Result != f.Result {
			t.Fatal("Boolean alias isolation", err)
		}
		f.Contract.LanguageLinkage = "c"
		f.Contract.Symbol = "change"
		if _, err := decodeDoc(t, d); err == nil {
			t.Fatal("C Boolean contract accepted")
		}
	}
}
