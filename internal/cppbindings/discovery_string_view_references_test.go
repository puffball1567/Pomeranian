package cppbindings

import (
	"bytes"
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestDiscoveryStringViewReferences(t *testing.T) {
	for _, tc := range []struct{ mode, native string }{{"string-view-ref-copy", "std::string_view &"}, {"string-view-const-ref-copy", "const std::string_view &"}, {"string-view-rvalue-ref-copy", "std::string_view &&"}, {"string-view-const-rvalue-ref-copy", "const std::string_view &&"}} {
		for _, member := range []bool{false, true} {
			root := discoveryASTFixture()
			root.Inner[0].Inner = append(root.Inner[0].Inner, discoveryNode{Kind: "TypeAliasDecl", Name: "string_view", Type: discoveryType{Qual: "std::string_view", Desugared: "std::basic_string_view<char>"}})
			node := discoveryNode{Kind: "FunctionDecl", Name: "read", Mangled: "read", Type: discoveryType{Qual: tc.native + " () noexcept"}}
			ns := discoveryNode{Kind: "NamespaceDecl", Name: "api"}
			symbol := "api::read"
			if member {
				node.Kind = "CXXMethodDecl"
				node.Type.Qual = tc.native + " () const & noexcept"
				ns.Inner = []discoveryNode{{Kind: "CXXRecordDecl", Name: "View", Tag: "struct", Complete: true, Inner: []discoveryNode{node}}}
				symbol = "api::View::read"
			} else {
				ns.Inner = []discoveryNode{node}
			}
			root.Inner = append(root.Inner, ns)
			b, _ := json.Marshal(root)
			p := DiscoveryPlan{Version: 1, Header: "api.hpp", Library: "views", Functions: []DiscoverySelection{{Name: "Read", Symbol: symbol, NoEscape: member, ResultPassing: tc.mode, ResultLifetime: "until-copy", TrustReason: "Reviewed view reference remains valid until bytes are copied."}}}
			out, err := GenerateDiscoveredCatalog(bytes.NewReader(b), p)
			if err != nil {
				t.Fatal(tc.mode, member, err)
			}
			c, err := Decode(bytes.NewReader(out))
			if err != nil {
				t.Fatal(err)
			}
			fs, err := c.Resolve([]Import{{Library: "views", Names: []Selection{{Name: "Read"}}}}, nil)
			if err != nil || fs[0].Result != kir.TypeString || fs[0].ForeignCPP.ResultPassing != tc.mode {
				t.Fatal("view mode lost", err)
			}
		}
	}
}
