package cppbindings

import (
	"bytes"
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestDiscoveryNativeStringResults(t *testing.T) {
	for _, mode := range []string{"string-value", "string-view-copy", "const-ref-copy", "ref-copy", "rvalue-ref-copy", "const-rvalue-ref-copy"} {
		root := discoveryASTFixture()
		root.Inner[0].Inner = append(root.Inner[0].Inner,
			discoveryNode{Kind: "TypeAliasDecl", Name: "string", Type: discoveryType{Qual: "std::string", Desugared: "std::basic_string<char>"}},
			discoveryNode{Kind: "TypeAliasDecl", Name: "string_view", Type: discoveryType{Qual: "std::string_view", Desugared: "std::basic_string_view<char>"}})
		result := map[string]string{"string-value": "std::string", "string-view-copy": "std::string_view", "const-ref-copy": "const std::string &", "ref-copy": "std::string &", "rvalue-ref-copy": "std::string &&", "const-rvalue-ref-copy": "const std::string &&"}[mode]
		root.Inner = append(root.Inner, discoveryNode{Kind: "NamespaceDecl", Name: "api", Inner: []discoveryNode{{Kind: "CXXRecordDecl", Tag: "struct", Name: "Text", Complete: true, Inner: []discoveryNode{{Kind: "CXXMethodDecl", Name: "read", Mangled: "read", Type: discoveryType{Qual: result + " () const & noexcept"}}}}}})
		b, _ := json.Marshal(root)
		life := "until-copy"
		if mode == "string-value" {
			life = ""
		}
		p := DiscoveryPlan{Version: 1, Header: "text.hpp", Library: "text", Functions: []DiscoverySelection{{Name: "Read", Symbol: "api::Text::read", NoEscape: true, TrustReason: "Reviewed owning string/value projection.", ResultPassing: mode, ResultLifetime: life}}}
		out, err := GenerateDiscoveredCatalog(bytes.NewReader(b), p)
		if err != nil {
			t.Fatal(mode, err)
		}
		c, err := Decode(bytes.NewReader(out))
		if err != nil {
			t.Fatal(err)
		}
		fs, err := c.Resolve([]Import{{Library: "text", Names: []Selection{{Name: "Read"}}}}, nil)
		if err != nil || fs[0].Result != kir.TypeString || fs[0].ForeignCPP.ResultPassing != mode {
			t.Fatal("string mode lost", mode, err)
		}
	}
}
