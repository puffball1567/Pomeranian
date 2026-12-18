package cppbindings

import (
	"bytes"
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestDiscoveryNativeReferenceResults(t *testing.T) {
	for _, s := range []struct {
		native, mode, life string
		result             kir.Type
	}{
		{"const long long &", "const-ref-copy", "until-copy", kir.TypeI64},
		{"long long &", "ref-copy", "until-copy", kir.TypeI64},
		{"Number &", "receiver-ref-discard", "until-discard", kir.TypeVoid},
		{"const Number &", "receiver-const-ref-discard", "until-discard", kir.TypeVoid},
		{"long long &&", "rvalue-ref-copy", "until-copy", kir.TypeI64},
		{"const long long &&", "const-rvalue-ref-copy", "until-copy", kir.TypeI64},
		{"Number &&", "receiver-rvalue-ref-discard", "until-discard", kir.TypeVoid},
		{"const Number &&", "receiver-const-rvalue-ref-discard", "until-discard", kir.TypeVoid},
	} {
		root := discoveryASTFixture()
		root.Inner = append(root.Inner, discoveryNode{Kind: "NamespaceDecl", Name: "api", Inner: []discoveryNode{{Kind: "CXXRecordDecl", Tag: "struct", Name: "Number", Complete: true, Inner: []discoveryNode{{Kind: "CXXMethodDecl", Name: "read", Mangled: "read", Type: discoveryType{Qual: s.native + " () const & noexcept"}}}}}})
		b, _ := json.Marshal(root)
		p := DiscoveryPlan{Version: 1, Header: "api.hpp", Library: "refs", Functions: []DiscoverySelection{{Name: "Read", Symbol: "api::Number::read", NoEscape: true, TrustReason: "Reviewed projected reference.", ResultPassing: s.mode, ResultLifetime: s.life}}}
		out, err := GenerateDiscoveredCatalog(bytes.NewReader(b), p)
		if err != nil {
			t.Fatal(s.mode, err)
		}
		c, err := Decode(bytes.NewReader(out))
		if err != nil {
			t.Fatal(err)
		}
		fs, err := c.Resolve([]Import{{Library: "refs", Names: []Selection{{Name: "Read"}}}}, nil)
		if err != nil || fs[0].Result != s.result || fs[0].ForeignCPP.ResultPassing != s.mode {
			t.Fatal("projected result lost", err)
		}
		p.Functions[0].ResultPassing = ""
		p.Functions[0].ResultLifetime = ""
		if _, err := GenerateDiscoveredCatalog(bytes.NewReader(b), p); err == nil {
			t.Fatal("unrequested reference projection inferred")
		}
	}
}

func TestDiscoveryNativeReferenceResultGuards(t *testing.T) {
	for _, s := range []DiscoverySelection{
		{ResultPassing: "ref-copy"}, {ResultLifetime: "until-copy"},
		{ResultPassing: "ref-copy", ResultLifetime: "receiver", NoEscape: true},
		{ResultPassing: "receiver-ref-discard", ResultLifetime: "until-copy", NoEscape: true},
		{ResultPassing: "ref", ResultLifetime: "until-copy", NoEscape: true},
	} {
		s.Name = "Read"
		s.Symbol = "api::Number::read"
		s.TrustReason = "Negative projection selection."
		p := DiscoveryPlan{Version: 1, Header: "api.hpp", Library: "refs", Functions: []DiscoverySelection{s}}
		if validateDiscoveryPlan(p) == nil {
			t.Fatal("invalid reference selection accepted")
		}
	}
}
