package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestOptionalPointerCatalog(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for _, mode := range []string{"optional-value-pointer-copy", "optional-value-const-pointer-copy", "optional-array-pointer-copy", "optional-array-const-pointer-copy"} {
			d := sample()
			f := &d.Libraries[0].Functions[0]
			value := kir.TypeU32
			if strings.Contains(mode, "array") {
				value = kir.ArrayType(3, kir.TypeU32)
			}
			f.Result = kir.RecordType([]kir.RecordField{{Name: "present", Type: kir.TypeBool}, {Name: "value", Type: value}})
			f.Contract.Symbol = "lookup"
			f.Contract.LanguageLinkage = linkage
			f.Contract.ParameterPassing = []string{"const-buffer", "value"}
			f.Contract.ResultPassing = mode
			f.Contract.ResultLifetime = "until-copy"
			c, err := decodeDoc(t, d)
			if err != nil {
				t.Fatal(err)
			}
			p, err := c.Prelude()
			if err != nil || !strings.Contains(string(p), "present:boolean") || !strings.Contains(string(p), mode) {
				t.Fatal("optional prelude", err)
			}
			imports := []Import{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "Read"}}}}
			a, err := c.Resolve(imports, nil)
			if err != nil {
				t.Fatal(err)
			}
			a[0].ForeignCPP.ResultLifetime = ""
			b, err := c.Resolve(imports, nil)
			if err != nil || b[0].ForeignCPP.ResultLifetime != "until-copy" {
				t.Fatal("optional alias isolation", err)
			}
		}
	}
}
