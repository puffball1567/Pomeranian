package cppbindings

import (
	"bytes"
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestDiscoveryOwnerlessReferenceResults(t *testing.T) {
	for _, mode := range []string{"const-ref-copy", "ref-copy", "rvalue-ref-copy", "const-rvalue-ref-copy"} {
		for _, zero := range []bool{false, true} {
			root := discoveryASTFixture()
			ret := map[string]string{"const-ref-copy": "const long long &", "ref-copy": "long long &", "rvalue-ref-copy": "long long &&", "const-rvalue-ref-copy": "const long long &&"}[mode]
			params := "long long &&"
			children := []discoveryNode{{Kind: "ParmVarDecl", Name: "value", Type: discoveryType{Qual: params}}}
			if zero {
				params = ""
				children = nil
			}
			root.Inner = append(root.Inner, discoveryNode{Kind: "NamespaceDecl", Name: "api", Inner: []discoveryNode{{Kind: "FunctionDecl", Name: "read", Mangled: "read", Type: discoveryType{Qual: ret + " (" + params + ") noexcept"}, Inner: children}}})
			b, _ := json.Marshal(root)
			p := DiscoveryPlan{Version: 1, Header: "api.hpp", Library: "values", Functions: []DiscoverySelection{{Name: "Read", Symbol: "api::read", NoEscape: !zero, ResultPassing: mode, ResultLifetime: "until-copy", TrustReason: "Reviewed argument/static reference remains valid until its owning copy is complete."}}}
			out, err := GenerateDiscoveredCatalog(bytes.NewReader(b), p)
			if err != nil {
				t.Fatal(mode, zero, err)
			}
			c, err := Decode(bytes.NewReader(out))
			if err != nil {
				t.Fatal(err)
			}
			fs, err := c.Resolve([]Import{{Library: "values", Names: []Selection{{Name: "Read"}}}}, nil)
			if err != nil || len(fs) != 1 || fs[0].Result != kir.TypeI64 || fs[0].ForeignCPP.ObjectOperation != "" || fs[0].ForeignCPP.ResultPassing != mode || fs[0].ForeignCPP.NoEscape == zero {
				t.Fatal("ownerless projection lost", mode, zero, err)
			}
		}
	}
}
