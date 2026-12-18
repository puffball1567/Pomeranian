package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestOutFieldsCatalog(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for _, mode := range []string{"out-fields", "out-fields-status"} {
			d := sample()
			f := &d.Libraries[0].Functions[0]
			f.Result = kir.RecordType([]kir.RecordField{{Name: "zeta", Type: kir.TypeI32}, {Name: "alpha", Type: kir.TypeU64}})
			if mode == "out-fields-status" {
				f.Result = kir.RecordType([]kir.RecordField{{Name: "status", Type: kir.TypeI8}, {Name: "value", Type: f.Result}})
			}
			f.Contract.Symbol = "read_fields"
			f.Contract.LanguageLinkage = linkage
			f.Contract.ResultPassing = mode
			f.Contract.OutputFields = []string{"zeta", "alpha"}
			f.Contract.ParameterPassing = []string{"const-buffer", "value"}
			c, err := decodeDoc(t, d)
			if err != nil {
				t.Fatal(err)
			}
			prelude, err := c.Prelude()
			if err != nil || !strings.Contains(string(prelude), "{alpha:uint64;zeta:int32}") {
				t.Fatal("record prelude", err)
			}
			imports := []Import{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "Read"}, {Name: "Change", Alias: "Again"}}}}
			first, err := c.Resolve(imports, nil)
			if err != nil {
				t.Fatal(err)
			}
			first[0].ForeignCPP.OutputFields[0] = "alpha"
			if first[1].ForeignCPP.OutputFields[0] != "zeta" {
				t.Fatal("alias shares output order")
			}
			again, err := c.Resolve(imports, nil)
			if err != nil || again[0].ForeignCPP.OutputFields[0] != "zeta" {
				t.Fatal("catalog shares output order", err)
			}
			f.Contract.OutputFields = []string{"alpha", "alpha"}
			if _, err := decodeDoc(t, d); err == nil {
				t.Fatal("duplicate output accepted")
			}
		}
	}
}
