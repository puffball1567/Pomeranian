package cppbindings

import (
	"bytes"
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestDiscoveryStringArrayReferenceTransport(t *testing.T) {
	typ := kir.ArrayType(2, kir.ArrayType(2, kir.TypeString))
	for _, member := range []bool{false, true} {
		for _, argument := range []struct{ spelling, mode string }{{"Rows", "value"}, {"const Rows &", "const-ref"}, {"Rows &&", "rvalue-ref"}, {"const Rows &&", "const-rvalue-ref"}} {
			for _, result := range []struct{ spelling, mode string }{{"Rows &", "ref-copy"}, {"const Rows &", "const-ref-copy"}, {"Rows &&", "rvalue-ref-copy"}, {"const Rows &&", "const-rvalue-ref-copy"}} {
				root := discoveryASTFixture()
				root.Inner[0].Inner = append(root.Inner[0].Inner, discoveryNode{Kind: "TypeAliasDecl", Name: "string", Type: discoveryType{Qual: "std::string", Desugared: "std::basic_string<char>"}})
				api := discoveryNode{Kind: "NamespaceDecl", Name: "api", Inner: []discoveryNode{{Kind: "TypeAliasDecl", Name: "Rows", Type: discoveryType{Qual: "std::array<std::array<std::string, 2>, 2>"}}}}
				node := discoveryNode{Kind: "FunctionDecl", Name: "read", Mangled: "read", Type: discoveryType{Qual: result.spelling + " (" + argument.spelling + ") noexcept"}, Inner: []discoveryNode{{Kind: "ParmVarDecl", Name: "value", Type: discoveryType{Qual: argument.spelling}}}}
				symbol := "api::read"
				if member {
					node.Kind = "CXXMethodDecl"
					node.Type.Qual = result.spelling + " (" + argument.spelling + ") const & noexcept"
					api.Inner = append(api.Inner, discoveryNode{Kind: "CXXRecordDecl", Tag: "struct", Name: "Holder", Complete: true, Inner: []discoveryNode{node}})
					symbol = "api::Holder::read"
				} else {
					api.Inner = append(api.Inner, node)
				}
				root.Inner = append(root.Inner, api)
				raw, _ := json.Marshal(root)
				plan := DiscoveryPlan{Version: 1, Header: "api.hpp", Library: "arrays", Functions: []DiscoverySelection{{Name: "Read", Symbol: symbol, NoEscape: member || argument.mode != "value", ResultPassing: result.mode, ResultLifetime: "until-copy", TrustReason: "Reviewed independently owned array result copied before backing storage expires."}}}
				data, err := GenerateDiscoveredCatalog(bytes.NewReader(raw), plan)
				if err != nil {
					t.Fatal(member, argument, result, err)
				}
				catalog, err := Decode(bytes.NewReader(data))
				if err != nil {
					t.Fatal(err)
				}
				functions, err := catalog.Resolve([]Import{{Library: "arrays", Names: []Selection{{Name: "Read"}}}}, nil)
				if err != nil {
					t.Fatal(err)
				}
				if len(functions) != 1 {
					t.Fatal("missing selected function")
				}
				f := functions[0]
				offset := 0
				if member {
					offset = 1
				}
				mode := "value"
				if len(f.ForeignCPP.ParameterPassing) != 0 {
					if len(f.ForeignCPP.ParameterPassing) != len(f.Parameters) {
						t.Fatal("incomplete argument category inventory")
					}
					mode = f.ForeignCPP.ParameterPassing[offset]
				}
				if len(f.Parameters) != offset+1 || f.Result != typ || f.Parameters[offset].Type != typ || mode != argument.mode || f.ForeignCPP.ResultPassing != result.mode {
					t.Fatal("owning array identity/category lost", f)
				}
				if _, err = catalog.Prelude(); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}
