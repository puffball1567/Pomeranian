package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestOutStatusCatalog(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for _, mode := range []string{"out-value-status", "out-buffer-status"} {
			d := sample()
			f := &d.Libraries[0].Functions[0]
			value := kir.TypeU32
			if mode == "out-buffer-status" {
				value = kir.ArrayType(3, kir.TypeU32)
			}
			f.Result = kir.RecordType([]kir.RecordField{{Name: "status", Type: kir.TypeI32}, {Name: "value", Type: value}})
			f.Contract.Symbol = "produce"
			f.Contract.LanguageLinkage = linkage
			f.Contract.ResultPassing = mode
			f.Contract.ParameterPassing = []string{"const-buffer", "value"}
			c, err := decodeDoc(t, d)
			if err != nil {
				t.Fatal(err)
			}
			prelude, err := c.Prelude()
			if err != nil || !strings.Contains(string(prelude), "{status:int32;value:") {
				t.Fatal("missing record prelude", err)
			}
			imports := []Import{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "Read"}}}}
			first, err := c.Resolve(imports, nil)
			if err != nil {
				t.Fatal(err)
			}
			first[0].Result = kir.TypeU32
			first[0].ForeignCPP.ResultPassing = ""
			again, err := c.Resolve(imports, nil)
			if err != nil || again[0].Result != f.Result || again[0].ForeignCPP.ResultPassing != mode {
				t.Fatal("status catalog aliased", err)
			}
			f.Contract.ResultPassing = ""
			f.Contract.NoEscape = false
			if _, err := decodeDoc(t, d); err == nil {
				t.Fatal("native record ABI accidentally admitted")
			}
		}
	}
}
