package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestOutputPassingCatalog(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		d := sample()
		f := &d.Libraries[0].Functions[0]
		f.Result = kir.RecordType([]kir.RecordField{{Name: "data", Type: kir.ArrayType(3, kir.TypeU8)}, {Name: "written", Type: kir.TypeU32}})
		f.Contract.Symbol = "read_data"
		f.Contract.LanguageLinkage = linkage
		f.Contract.ResultPassing = "out-fields"
		f.Contract.OutputFields = []string{"written", "data"}
		f.Contract.OutputPassing = []string{"pointer", "buffer"}
		f.Contract.ParameterPassing = []string{"const-buffer", "value"}
		if linkage == "cpp" {
			f.Contract.OutputPassing[0] = "reference"
		}
		c, err := decodeDoc(t, d)
		if err != nil {
			t.Fatal(err)
		}
		prelude, err := c.Prelude()
		if err != nil || !strings.Contains(string(prelude), "{data:uint8[3];written:uint32}") {
			t.Fatal("prelude", err)
		}
		imports := []Import{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "Read"}, {Name: "Change", Alias: "Again"}}}}
		a, err := c.Resolve(imports, nil)
		if err != nil {
			t.Fatal(err)
		}
		a[0].ForeignCPP.OutputPassing[1] = "pointer"
		if a[1].ForeignCPP.OutputPassing[1] != "buffer" {
			t.Fatal("mode alias isolation")
		}
		b, err := c.Resolve(imports, nil)
		if err != nil || b[0].ForeignCPP.OutputPassing[1] != "buffer" {
			t.Fatal("catalog mutated", err)
		}
	}
}
