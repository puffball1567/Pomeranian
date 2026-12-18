package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestPointerResultCatalog(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for _, mode := range []string{"array-pointer-copy", "array-const-pointer-copy"} {
			d := sample()
			f := &d.Libraries[0].Functions[0]
			f.Result = kir.ArrayType(3, kir.TypeU32)
			f.Contract.Symbol = "pointer_result"
			f.Contract.LanguageLinkage = linkage
			f.Contract.ParameterPassing = []string{"const-buffer", "value"}
			f.Contract.ResultPassing = mode
			f.Contract.ResultLifetime = "until-copy"
			c, err := decodeDoc(t, d)
			if err != nil {
				t.Fatal(err)
			}
			p, err := c.Prelude()
			if err != nil || !strings.Contains(string(p), mode) || !strings.Contains(string(p), "until-copy") {
				t.Fatal("pointer prelude", err)
			}
			imports := []Import{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "Read"}}}}
			a, err := c.Resolve(imports, nil)
			if err != nil {
				t.Fatal(err)
			}
			a[0].ForeignCPP.ResultLifetime = ""
			b, err := c.Resolve(imports, nil)
			if err != nil || b[0].ForeignCPP.ResultLifetime != "until-copy" {
				t.Fatal("catalog mutated", err)
			}
			f.Contract.ResultLifetime = ""
			if _, err := decodeDoc(t, d); err == nil {
				t.Fatal("missing lifetime accepted")
			}
		}
	}
}
