package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestOutputStringsCatalog(t *testing.T) {
	for _, status := range []kir.Type{kir.TypeVoid, kir.TypeBool, kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64, kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64} {
		d := sample()
		f := &d.Libraries[0].Functions[0]
		value := kir.RecordType([]kir.RecordField{{Name: "text", Type: kir.TypeString}, {Name: "copy", Type: kir.TypeString}, {Name: "written", Type: kir.TypeU32}})
		f.Result = value
		f.Contract.ResultPassing = "out-fields"
		if status != kir.TypeVoid {
			f.Result = kir.RecordType([]kir.RecordField{{Name: "status", Type: status}, {Name: "value", Type: value}})
			f.Contract.ResultPassing += "-status"
		}
		f.Contract.NoEscape = true
		f.Contract.OutputFields = []string{"text", "copy", "written"}
		f.Contract.OutputPassing = []string{"reference", "reference", "pointer"}
		catalog, err := decodeDoc(t, d)
		if err != nil {
			t.Fatal(err)
		}
		prelude, err := catalog.Prelude()
		if err != nil || !strings.Contains(string(prelude), "reference") {
			t.Fatal("string output prelude", err)
		}
		imports := []Import{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "Read"}}}}
		first, err := catalog.Resolve(imports, nil)
		if err != nil {
			t.Fatal(err)
		}
		first[0].ForeignCPP.OutputFields[0] = "written"
		first[0].ForeignCPP.OutputPassing[0] = "pointer"
		second, err := catalog.Resolve(imports, nil)
		if err != nil || second[0].Result != f.Result || second[0].ForeignCPP.OutputFields[0] != "text" || second[0].ForeignCPP.OutputPassing[0] != "reference" {
			t.Fatal("string output alias isolation", err)
		}
		f.Contract.OutputPassing[0] = "pointer"
		if _, err := decodeDoc(t, d); err == nil {
			t.Fatal("string pointer output accepted")
		}
		f.Contract.OutputPassing[0] = "reference"
		f.Contract.LanguageLinkage = "c"
		f.Contract.Symbol = "change"
		if _, err := decodeDoc(t, d); err == nil {
			t.Fatal("C owning string output accepted")
		}
	}
}
