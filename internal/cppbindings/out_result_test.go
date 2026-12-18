package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestOutResultCatalog(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for _, mode := range []string{"out-value", "out-buffer"} {
			d := sample()
			f := &d.Libraries[0].Functions[0]
			f.Result = kir.TypeU32
			if mode == "out-buffer" {
				f.Result = kir.ArrayType(4, kir.TypeU32)
			}
			f.Contract.Symbol = "output"
			f.Contract.LanguageLinkage = linkage
			f.Contract.ResultPassing = mode
			f.Contract.ParameterPassing = []string{"const-buffer", "value"}
			c, err := decodeDoc(t, d)
			if err != nil {
				t.Fatal(err)
			}
			data, err := c.Prelude()
			if err != nil || !strings.Contains(string(data), mode) {
				t.Fatal("output prelude lost", err)
			}
			imports := []Import{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "Read"}}}}
			first, err := c.Resolve(imports, nil)
			if err != nil {
				t.Fatal(err)
			}
			first[0].ForeignCPP.ResultPassing = ""
			again, err := c.Resolve(imports, nil)
			if err != nil || again[0].ForeignCPP.ResultPassing != mode {
				t.Fatal("catalog mutation", err)
			}
			f.Contract.NoEscape = false
			if _, err := decodeDoc(t, d); err == nil {
				t.Fatal("escaping output accepted")
			}
		}
	}
}
