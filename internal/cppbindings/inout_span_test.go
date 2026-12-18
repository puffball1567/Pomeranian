package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestInOutSpanCatalog(t *testing.T) {
	for _, mode := range []string{"inout-span", "inout-span-fixed"} {
		for _, typ := range []kir.Type{kir.ArrayType(0, kir.TypeBool), kir.ArrayType(3, kir.TypeU8), kir.ArrayType(3, kir.TypeString), kir.ArrayType(2, kir.ArrayType(2, kir.TypeString))} {
			d := sample()
			f := &d.Libraries[0].Functions[0]
			f.Parameters = []kir.Value{{Name: "input", Type: typ}, {Name: "bias", Type: kir.TypeU32}}
			f.Result = typ
			f.Contract.ResultPassing = mode
			f.Contract.ParameterPassing = []string{"value", "value"}
			f.Contract.NoEscape = true
			f.Contract.NativeArgumentOrder = []int{1, 0}
			catalog, err := decodeDoc(t, d)
			if err != nil {
				t.Fatal(err)
			}
			prelude, err := catalog.Prelude()
			if err != nil || !strings.Contains(string(prelude), mode) {
				t.Fatal("span prelude", err)
			}
			imports := []Import{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "Rotate"}}}}
			first, err := catalog.Resolve(imports, nil)
			if err != nil {
				t.Fatal(err)
			}
			first[0].ForeignCPP.ParameterPassing[0] = "const-ref"
			first[0].ForeignCPP.NativeArgumentOrder[0] = 0
			second, err := catalog.Resolve(imports, nil)
			if err != nil || second[0].ForeignCPP.ParameterPassing[0] != "value" || second[0].ForeignCPP.NativeArgumentOrder[0] != 1 || second[0].Result != typ {
				t.Fatal("mutable span alias isolation", err)
			}
			f.Contract.LanguageLinkage = "c"
			if _, err := decodeDoc(t, d); err == nil {
				t.Fatal("C span catalog accepted")
			}
		}
	}
}
