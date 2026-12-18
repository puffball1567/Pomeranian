package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestOptionalArrayInputCatalog(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for _, mode := range []string{"optional-array-const-pointer", "optional-array-const-buffer"} {
			d := sample()
			f := &d.Libraries[0].Functions[0]
			f.Parameters = []kir.Value{{Name: "input", Type: kir.RecordType([]kir.RecordField{
				{Name: "present", Type: kir.TypeBool}, {Name: "value", Type: kir.ArrayType(3, kir.TypeU32)},
			})}}
			f.Result = kir.TypeU32
			f.Contract.Symbol = "read_array"
			f.Contract.LanguageLinkage = linkage
			f.Contract.ParameterPassing = []string{mode}
			f.Contract.NoEscape = true
			c, err := decodeDoc(t, d)
			if err != nil {
				t.Fatal(err)
			}
			prelude, err := c.Prelude()
			if err != nil || !strings.Contains(string(prelude), mode) || !strings.Contains(string(prelude), "present:boolean") {
				t.Fatal("optional array prelude", err)
			}
			imports := []Import{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "Read"}}}}
			a, err := c.Resolve(imports, nil)
			if err != nil {
				t.Fatal(err)
			}
			a[0].ForeignCPP.ParameterPassing[0] = "value"
			b, err := c.Resolve(imports, nil)
			if err != nil || b[0].ForeignCPP.ParameterPassing[0] != mode {
				t.Fatal("optional array alias isolation", err)
			}
		}
	}
}
