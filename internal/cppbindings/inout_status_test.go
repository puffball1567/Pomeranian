package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestInOutStatusCatalog(t *testing.T) {
	for _, mode := range []string{"inout-value-status", "inout-buffer-status", "inout-buffer-uncounted-status", "inout-ref-status", "inout-array-ref-status", "inout-span-status", "inout-span-fixed-status"} {
		value := kir.TypeU8
		if strings.Contains(mode, "buffer") || strings.Contains(mode, "array") || strings.Contains(mode, "span") {
			value = kir.ArrayType(3, kir.TypeU8)
		}
		d := sample()
		f := &d.Libraries[0].Functions[0]
		f.Parameters = []kir.Value{{Name: "input", Type: value}, {Name: "code", Type: kir.TypeI32}}
		f.Result = kir.RecordType([]kir.RecordField{{Name: "status", Type: kir.TypeI32}, {Name: "value", Type: value}})
		f.Contract.ResultPassing = mode
		f.Contract.NoEscape = true
		f.Contract.ParameterPassing = []string{"value", "value"}
		if mode == "inout-buffer-status" {
			f.Contract.NativeArgumentOrder = []int{2, 0, 1}
		} else {
			f.Contract.NativeArgumentOrder = []int{1, 0}
		}
		catalog, err := decodeDoc(t, d)
		if err != nil {
			t.Fatal(err)
		}
		prelude, err := catalog.Prelude()
		if err != nil || !strings.Contains(string(prelude), mode) {
			t.Fatal("status prelude", err)
		}
		imports := []Import{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "Update"}}}}
		first, err := catalog.Resolve(imports, nil)
		if err != nil {
			t.Fatal(err)
		}
		first[0].ForeignCPP.ParameterPassing[0] = "const-ref"
		first[0].ForeignCPP.NativeArgumentOrder[0] = 0
		second, err := catalog.Resolve(imports, nil)
		if err != nil || second[0].ForeignCPP.ParameterPassing[0] != "value" || second[0].Result != f.Result || second[0].ForeignCPP.NativeArgumentOrder[0] == 0 {
			t.Fatal("status alias isolation", err)
		}
		f.Result = value
		if _, err := decodeDoc(t, d); err == nil {
			t.Fatal("missing status record accepted")
		}
	}
}
