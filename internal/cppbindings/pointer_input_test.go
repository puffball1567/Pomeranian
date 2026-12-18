package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestPointerInputCatalog(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for _, mode := range []string{"value-const-pointer", "optional-value-const-pointer", "array-const-pointer"} {
			d := sample()
			f := &d.Libraries[0].Functions[0]
			typ := kir.TypeU32
			if mode == "array-const-pointer" {
				typ = kir.ArrayType(3, typ)
			}
			if mode == "optional-value-const-pointer" {
				typ = kir.RecordType([]kir.RecordField{{Name: "present", Type: kir.TypeBool}, {Name: "value", Type: typ}})
			}
			f.Parameters = []kir.Value{{Name: "input", Type: typ}}
			f.Result = kir.TypeU32
			f.Contract.Symbol = "read_input"
			f.Contract.LanguageLinkage = linkage
			f.Contract.ParameterPassing = []string{mode}
			f.Contract.NoEscape = true
			c, err := decodeDoc(t, d)
			if err != nil {
				t.Fatal(err)
			}
			p, err := c.Prelude()
			if err != nil || !strings.Contains(string(p), mode) {
				t.Fatal("pointer input prelude", err)
			}
			imports := []Import{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "Read"}}}}
			a, err := c.Resolve(imports, nil)
			if err != nil {
				t.Fatal(err)
			}
			a[0].ForeignCPP.ParameterPassing[0] = "value"
			b, err := c.Resolve(imports, nil)
			if err != nil || b[0].ForeignCPP.ParameterPassing[0] != mode {
				t.Fatal("pointer input alias isolation", err)
			}
		}
	}
}
