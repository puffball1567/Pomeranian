package cppbindings

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestComputedConstructorNoexceptRequiresLiveDiscovery(t *testing.T) {
	root := discoveryASTFixture()
	root.Inner = append(root.Inner, discoveryNode{Kind: "CXXRecordDecl", Tag: "struct", Name: "Owner", Complete: true,
		Inner: []discoveryNode{{Kind: "CXXConstructorDecl", Name: "Owner", Type: discoveryType{Qual: "void (int) noexcept(policy)"},
			Inner: []discoveryNode{{Kind: "ParmVarDecl", Type: discoveryType{Qual: "int"}}}}}})
	ast, err := json.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	selection := nestedDiscoverySelection("Create", "Owner::Owner")
	selection.Signature = &DiscoverySignature{Parameters: []kir.Type{kir.TypeI32}, Result: kir.TypeVoid}
	plan := DiscoveryPlan{Version: 1, Header: "api.hpp", Library: "constructors", Functions: []DiscoverySelection{selection}}
	if out, err := GenerateDiscoveredCatalog(bytes.NewReader(ast), plan); len(out) != 0 ||
		err == nil || !strings.Contains(err.Error(), "unsupported exception") {
		t.Fatalf("AST-only discovery accepted an unchecked computed constructor: %q (%v)", out, err)
	}
}
