package cppbindings

import (
	"bytes"
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestFloatingBindingPrelude(t *testing.T) {
	for _, typ := range []kir.Type{kir.TypeF32, kir.TypeF64} {
		f := definition{Name: "Identity", Parameters: []kir.Value{{Name: "value", Type: typ}}, Result: typ, Contract: &kir.ForeignCPP{Header: "numbers.hpp", Symbol: "identity", Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Reviewed native scalar fixture."}}
		b, err := json.Marshal(document{Version: 1, Libraries: []library{{Name: "numbers", Functions: []definition{f}}}})
		if err != nil {
			t.Fatal(err)
		}
		c, err := Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		prelude, err := c.Prelude()
		if err != nil {
			t.Fatal(err)
		}
		name := "float32"
		if typ == kir.TypeF64 {
			name = "float64"
		}
		if !strings.Contains(string(prelude), "p0:"+name+"):"+name) {
			t.Fatal("floating declaration transport lost", string(prelude))
		}
	}
}
