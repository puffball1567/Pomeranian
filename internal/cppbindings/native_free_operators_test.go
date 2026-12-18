package cppbindings

import (
	"bytes"
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestNativeFreeOperatorCatalog(t *testing.T) {
	for _, symbol := range []string{"operator+", "native::operator+", "native::operator==", "native::operator~", "native::operator^"} {
		d := nativeSample()
		f := &d.Libraries[0].Functions[1]
		f.Contract.ObjectOperation = "factory"
		f.Contract.Symbol = symbol
		f.Contract.ParameterPassing = []string{"const-ref"}
		f.Result = d.Libraries[0].Functions[0].Result
		c, err := decodeDoc(t, d)
		if err != nil {
			t.Fatal(symbol, err)
		}
		selections := []Import{{Library: "native", Names: []Selection{{Name: "Read", Alias: "Operate"}}}}
		fs, err := c.Resolve(selections, nil)
		if err != nil || fs[0].ForeignCPP.Symbol != symbol || fs[0].Name != "Operate" {
			t.Fatal("free operator resolution", err)
		}
		fs[0].ForeignCPP.Symbol = "changed"
		fs[0].ForeignCPP.ParameterPassing[0] = "value"
		again, err := c.Resolve(selections, nil)
		if err != nil || again[0].ForeignCPP.Symbol != symbol || again[0].ForeignCPP.ParameterPassing[0] != "const-ref" {
			t.Fatal("operator target/passing changed shared catalog", err)
		}
		prelude, err := c.Prelude()
		if err != nil || !bytes.Contains(prelude, []byte(symbol)) {
			t.Fatal("operator prelude", err)
		}
	}
}
func TestFreeOperatorDiscoveryPlan(t *testing.T) {
	for _, symbol := range []string{"operator+", "operator<", "native::operator+=", "native::operator^"} {
		p := discoveryTestPlan()
		p.Functions[0].Symbol = symbol
		raw, _ := json.Marshal(p)
		round, err := DecodeDiscoveryPlan(bytes.NewReader(raw))
		if err != nil || round.Functions[0].Symbol != symbol {
			t.Fatal("free operator selector lost", symbol, err)
		}
	}
	for _, symbol := range []string{"operator bool", "operator[]", "operator()", "operator=", "::operator+", "native()::operator+", "native::operator+<int>", "native::operator+;f()"} {
		p := discoveryTestPlan()
		p.Functions[0].Symbol = symbol
		if validateDiscoveryPlan(p) == nil {
			t.Fatal("unsafe or member-only global operator accepted", symbol)
		}
	}
	d := nativeSample()
	f := &d.Libraries[0].Functions[1]
	f.Contract.ObjectOperation = "factory"
	f.Contract.Symbol = "operator+"
	f.Contract.ParameterPassing = []string{"value"}
	f.Parameters[0].Type = kir.TypeU64
	f.Result = d.Libraries[0].Functions[0].Result
	if _, err := decodeDoc(t, d); err == nil {
		t.Fatal("operator with no native owner operands accepted")
	}
}
