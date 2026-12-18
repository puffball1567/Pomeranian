package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func nativeSample() document {
	owner := kir.NativeObjectType("native/counter.hpp", "native::Counter")
	contract := func(op, name string) *kir.ForeignCPP {
		return &kir.ForeignCPP{Header: "native/counter.hpp", Symbol: name, ObjectOperation: op, Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Synchronous nonescaping native object API."}
	}
	return document{Version: 1, Libraries: []library{{Name: "native", Functions: []definition{
		{Name: "Create", Parameters: []kir.Value{{Name: "n", Type: kir.TypeI64}}, Result: owner, Contract: contract("constructor", "native::Counter")},
		{Name: "Read", Parameters: []kir.Value{{Name: "self", Type: owner}}, Result: kir.TypeI64, Contract: contract("const-method", "read")},
		{Name: "Add", Parameters: []kir.Value{{Name: "self", Type: owner}, {Name: "n", Type: kir.TypeI64}}, Result: kir.TypeVoid, Contract: contract("method", "add")},
	}}}}
}

func TestNativeObjectCatalog(t *testing.T) {
	c, err := decodeDoc(t, nativeSample())
	if err != nil {
		t.Fatal(err)
	}
	functions, err := c.Resolve([]Import{{Library: "native", Names: []Selection{{Name: "Add", Alias: "Increment"}, {Name: "Create"}, {Name: "Read"}}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if functions[0].Name != "Increment" || functions[0].ForeignCPP.ObjectOperation != "method" {
		t.Fatal("native binding lost identity")
	}
	if err := validateFunctions(functions); err != nil {
		t.Fatal(err)
	}
	prelude, err := c.Prelude()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(prelude), `CppObject<"native/counter.hpp","native::Counter">`) || !strings.Contains(string(prelude), `objectOperation`) {
		t.Fatalf("missing native transport: %s", prelude)
	}
	functions[0].ForeignCPP.ObjectOperation = "constructor"
	again, err := c.Resolve([]Import{{Library: "native", Names: []Selection{{Name: "Add"}}}}, nil)
	if err != nil || again[0].ForeignCPP.ObjectOperation != "method" {
		t.Fatal("resolve mutated catalog")
	}
	for _, change := range []func(*definition){
		func(f *definition) { f.Contract.NoEscape = false },
		func(f *definition) { f.Contract.Symbol = "other::Counter" },
		func(f *definition) { f.Contract.Header = "other.hpp" },
		func(f *definition) { f.Contract.LanguageLinkage = "c" },
		func(f *definition) { f.Contract.TemplateArguments = []kir.Type{kir.TypeI64} },
		func(f *definition) { f.Parameters[0].Type = kir.TypeString },
	} {
		d := nativeSample()
		change(&d.Libraries[0].Functions[0])
		if _, err := decodeDoc(t, d); err == nil {
			t.Fatal("invalid unselected constructor accepted")
		}
	}
}
