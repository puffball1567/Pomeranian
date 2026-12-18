package cppbindings

import (
	"bytes"
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestDiscoveryScalarConversionAliases(t *testing.T) {
	for _, target := range []string{"long long", "long"} {
		root := discoveryASTFixture()
		root.Inner[0].Inner[6].Type.Desugared = target
		root.Inner = append(root.Inner, discoveryNode{Kind: "NamespaceDecl", Name: "api", Inner: []discoveryNode{
			{Kind: "TypeAliasDecl", Name: "Alias", Type: discoveryType{Qual: "Number"}},
			{Kind: "CXXRecordDecl", Tag: "struct", Name: "Number", Complete: true, Inner: []discoveryNode{{Kind: "CXXConversionDecl", Name: "operator " + target, Mangled: "conversion", Type: discoveryType{Qual: target + " () const & noexcept"}}}},
		}})
		p := DiscoveryPlan{Version: 1, Library: "convert", Header: "api.hpp", Functions: []DiscoverySelection{{Name: "Read", Symbol: "api::Alias::operator std::int64_t", NoEscape: true, TrustReason: "Reviewed scalar conversion."}}}
		b, _ := json.Marshal(root)
		raw, err := GenerateDiscoveredCatalog(bytes.NewReader(b), p)
		if err != nil {
			t.Fatal(target, err)
		}
		c, err := Decode(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		fs, err := c.Resolve([]Import{{Library: "convert", Names: []Selection{{Name: "Read"}}}}, nil)
		if err != nil || fs[0].Result != kir.TypeI64 || fs[0].ForeignCPP.Symbol != "operator std::int64_t" || fs[0].ForeignCPP.ReceiverQualifier != "&" {
			t.Fatal("canonical conversion lost", err)
		}
		number := &root.Inner[len(root.Inner)-1].Inner[1]
		number.Inner[0].Type.Qual += "(policy)"
		computed, err := json.Marshal(root)
		if err != nil {
			t.Fatal(err)
		}
		if out, err := GenerateDiscoveredCatalog(bytes.NewReader(computed), p); err == nil || len(out) != 0 {
			t.Fatal("conversion accepted without live verification of computed noexcept")
		}
		p.Functions[0].Symbol = "api::Alias::operator std::uint64_t"
		if _, err := GenerateDiscoveredCatalog(bytes.NewReader(b), p); err == nil {
			t.Fatal("wrong target type accepted")
		}
	}
}
