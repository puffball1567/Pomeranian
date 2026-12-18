package cppbindings

import (
	"bytes"
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestNativeOperatorCatalog(t *testing.T) {
	for _, name := range []string{"operator+", "operator==", "operator[]", "operator()", "operator++", "operator+=", "operator bool"} {
		d := nativeSample()
		d.Libraries[0].Functions[1].Contract.Symbol = name
		if name == "operator bool" {
			d.Libraries[0].Functions[1].Result = kir.TypeBool
		}
		c, err := decodeDoc(t, d)
		if err != nil {
			t.Fatal(name, err)
		}
		selection := []Import{{Library: "native", Names: []Selection{{Name: "Read", Alias: "Operation"}}}}
		fs, err := c.Resolve(selection, nil)
		if err != nil || fs[0].Name != "Operation" || fs[0].ForeignCPP.Symbol != name {
			t.Fatal("operator identity", err)
		}
		fs[0].ForeignCPP.Symbol = "changed"
		again, err := c.Resolve(selection, nil)
		if err != nil || again[0].ForeignCPP.Symbol != name {
			t.Fatal("resolved operator changed catalog", err)
		}
		prelude, err := c.Prelude()
		if err != nil || !bytes.Contains(prelude, []byte(name)) {
			t.Fatal("operator prelude lost target", err)
		}
	}
}
func TestOperatorDiscoveryPlanValidation(t *testing.T) {
	for _, name := range []string{"operator+", "operator==", "operator[]", "operator()", "operator++", "operator bool"} {
		p := discoveryTestPlan()
		p.Functions[0].Symbol = "native::Counter::" + name
		b, _ := json.Marshal(p)
		round, err := DecodeDiscoveryPlan(bytes.NewReader(b))
		if err != nil || round.Functions[0].Symbol != p.Functions[0].Symbol {
			t.Fatal("operator selector changed", err)
		}
	}
	for _, name := range []string{"native::Counter::operator+;run()", "native::Counter::operator+<int>", "native::Counter::operator new", "native::Counter::operator int*", "native::Counter::operator std::uint64_t*", "native::Counter::operator bool ", "native::bad()::operator+", "operator bool", "::native::Counter::operator+"} {
		p := discoveryTestPlan()
		p.Functions[0].Symbol = name
		if validateDiscoveryPlan(p) == nil {
			t.Fatal("unsafe/unsupported operator selector accepted", name)
		}
	}
	// A member-only operator cannot enter ordinary foreign callable validation.
	d := nativeSample()
	d.Libraries[0].Functions[1].Contract.ObjectOperation = ""
	d.Libraries[0].Functions[1].Contract.Symbol = "native::operator()"
	if _, err := decodeDoc(t, d); err == nil {
		t.Fatal("member validation widened global symbols")
	}
}
func TestDeletedDiscoveryDeclaration(t *testing.T) {
	x := discoveryIndex{}
	for _, kind := range []string{"FunctionDecl", "CXXMethodDecl", "CXXConversionDecl"} {
		var n discoveryNode
		if err := json.Unmarshal([]byte(`{"kind":"`+kind+`","name":"operator bool","explicitlyDeleted":true}`), &n); err != nil {
			t.Fatal(err)
		}
		_, err := x.functionDefinition(DiscoveryPlan{}, DiscoverySelection{}, discoveryFunction{node: n}, nil)
		if err == nil || !strings.Contains(err.Error(), "deleted") {
			t.Fatal("deleted declaration reached mapping", kind, err)
		}
	}
}
