package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestNativeEnumCatalog(t *testing.T) {
	typ := kir.NativeEnumType("native/enums.hpp", "native::Mode", kir.TypeU8)
	doc := document{Version: 1, Libraries: []library{{Name: "modes", Functions: []definition{
		{Name: "Ready", Result: typ, Contract: &kir.ForeignCPP{Header: "native/enums.hpp", Symbol: "native::Mode::Ready", Effects: "pure", NoThrow: true, Safety: "trusted", TrustReason: "Reviewed scoped enum member.", ResultPassing: "enum-member"}},
		{Name: "Echo", Parameters: []kir.Value{{Name: "value", Type: typ}}, Result: typ, Contract: &kir.ForeignCPP{Header: "native/enums.hpp", Symbol: "native::echo", Effects: "pure", NoThrow: true, Safety: "trusted", TrustReason: "Reviewed scalar enum identity."}},
	}}}}
	c, err := decodeDoc(t, doc)
	if err != nil {
		t.Fatal(err)
	}
	b, err := c.Prelude()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `CppEnum<"native/enums.hpp","native::Mode",uint8>`) || !strings.Contains(string(b), "enum-member") {
		t.Fatal("enum identity lost in source transport", string(b))
	}
	f, err := c.Resolve([]Import{{Library: "modes", Names: []Selection{{Name: "Ready", Alias: "Selected"}, {Name: "Echo"}}}}, nil)
	if err != nil || f[0].Name != "Selected" || f[0].Result != typ || f[1].Parameters[0].Type != typ {
		t.Fatal("enum catalog resolution", err, f)
	}
	if err = validateFunctions(f); err != nil {
		t.Fatal(err)
	}
}
