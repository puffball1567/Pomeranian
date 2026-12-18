package cppbindings

import (
	"bytes"
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestDiscoveryFreeReferenceResults(t *testing.T) {
	for _, mode := range []string{"const-ref-copy", "ref-copy", "rvalue-ref-copy", "const-rvalue-ref-copy"} {
		for _, static := range []bool{false, true} {
			result := map[string]string{"const-ref-copy": "const long long &", "ref-copy": "long long &", "rvalue-ref-copy": "long long &&", "const-rvalue-ref-copy": "const long long &&"}[mode]
			root := discoveryASTFixture()
			node := discoveryNode{Kind: "FunctionDecl", Name: "read", Mangled: "read", Type: discoveryType{Qual: result + " (const Number &) noexcept"}, Inner: []discoveryNode{{Kind: "ParmVarDecl", Name: "value", Type: discoveryType{Qual: "const Number &"}}}}
			ns := discoveryNode{Kind: "NamespaceDecl", Name: "api", Inner: []discoveryNode{{Kind: "CXXRecordDecl", Tag: "struct", Name: "Number", Complete: true}}}
			symbol := "api::read"
			if static {
				node.Kind = "CXXMethodDecl"
				node.Storage = "static"
				ns.Inner = append(ns.Inner, discoveryNode{Kind: "CXXRecordDecl", Tag: "struct", Name: "Bridge", Complete: true, Inner: []discoveryNode{node}})
				symbol = "api::Bridge::read"
			} else {
				ns.Inner = append(ns.Inner, node)
			}
			root.Inner = append(root.Inner, ns)
			b, _ := json.Marshal(root)
			p := DiscoveryPlan{Version: 1, Header: "api.hpp", Library: "refs", Functions: []DiscoverySelection{{Name: "Read", Symbol: symbol, NoEscape: true, TrustReason: "Reviewed nonescaping scalar reference copy.", ResultPassing: mode, ResultLifetime: "until-copy"}}}
			out, err := GenerateDiscoveredCatalog(bytes.NewReader(b), p)
			if err != nil {
				t.Fatal(mode, static, err)
			}
			c, err := Decode(bytes.NewReader(out))
			if err != nil {
				t.Fatal(err)
			}
			fs, err := c.Resolve([]Import{{Library: "refs", Names: []Selection{{Name: "Read"}}}}, nil)
			if err != nil || len(fs) != 1 || fs[0].Result != kir.TypeI64 || fs[0].ForeignCPP.ObjectOperation != "function" || fs[0].ForeignCPP.ResultPassing != mode {
				t.Fatal("free reference projection lost", err)
			}
			if fs[0].Parameters[0].Ownership != kir.OwnershipBorrow {
				t.Fatal("free reference changed borrowing")
			}
			p.Functions[0].ResultPassing = ""
			p.Functions[0].ResultLifetime = ""
			if _, err = GenerateDiscoveredCatalog(bytes.NewReader(b), p); err == nil {
				t.Fatal("free reference projection inferred")
			}
		}
	}
}
