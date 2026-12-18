package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestInOutCatalog(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		modes := []string{"inout-value", "inout-buffer", "inout-buffer-uncounted"}
		if linkage == "cpp" {
			modes = append(modes, "inout-ref", "inout-array-ref")
		}
		for _, mode := range modes {
			d := sample()
			f := &d.Libraries[0].Functions[0]
			typ := kir.TypeU32
			if mode == "inout-buffer" || mode == "inout-buffer-uncounted" || mode == "inout-array-ref" {
				typ = kir.ArrayType(3, typ)
			}
			f.Parameters = []kir.Value{{Name: "seed", Type: typ}, {Name: "bias", Type: kir.TypeU32}}
			f.Result = typ
			f.Contract.Symbol = "mutate"
			f.Contract.LanguageLinkage = linkage
			f.Contract.ParameterPassing = []string{"value", "value"}
			f.Contract.ResultPassing = mode
			f.Contract.NoEscape = true
			if mode == "inout-buffer" {
				f.Contract.NativeArgumentOrder = []int{2, 0, 1}
			}
			c, err := decodeDoc(t, d)
			if err != nil {
				t.Fatal(err)
			}
			p, err := c.Prelude()
			if err != nil || !strings.Contains(string(p), mode) {
				t.Fatal("inout prelude", err)
			}
			imports := []Import{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "Update"}}}}
			a, err := c.Resolve(imports, nil)
			if err != nil {
				t.Fatal(err)
			}
			a[0].ForeignCPP.ParameterPassing[0] = "const-ref"
			if mode == "inout-buffer" {
				a[0].ForeignCPP.NativeArgumentOrder[0] = 0
			}
			b, err := c.Resolve(imports, nil)
			if err != nil || b[0].ForeignCPP.ParameterPassing[0] != "value" {
				t.Fatal("inout alias isolation", err)
			}
			if mode == "inout-buffer" && b[0].ForeignCPP.NativeArgumentOrder[0] != 2 {
				t.Fatal("native order alias isolation")
			}
		}
	}
}

func TestInOutStringCatalog(t *testing.T) {
	for _, shape := range []struct {
		mode string
		typ  kir.Type
	}{{"inout-ref", kir.TypeString}, {"inout-array-ref", kir.ArrayType(0, kir.TypeString)}, {"inout-array-ref", kir.ArrayType(3, kir.TypeString)}} {
		d := sample()
		f := &d.Libraries[0].Functions[0]
		f.Parameters = []kir.Value{{Name: "input", Type: shape.typ}}
		f.Result = shape.typ
		f.Contract.Symbol = "mutate"
		f.Contract.LanguageLinkage = "cpp"
		f.Contract.ResultPassing = shape.mode
		f.Contract.ParameterPassing = []string{"value"}
		f.Contract.NoEscape = true
		c, err := decodeDoc(t, d)
		if err != nil {
			t.Fatal(err)
		}
		p, err := c.Prelude()
		if err != nil || !strings.Contains(string(p), shape.mode) {
			t.Fatal("string inout prelude", err)
		}
		imports := []Import{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "Update"}}}}
		a, err := c.Resolve(imports, nil)
		if err != nil {
			t.Fatal(err)
		}
		a[0].ForeignCPP.ParameterPassing[0] = "string-value"
		b, err := c.Resolve(imports, nil)
		if err != nil || b[0].ForeignCPP.ParameterPassing[0] != "value" || b[0].Result != shape.typ {
			t.Fatal("string inout alias isolation", err)
		}
	}
}
