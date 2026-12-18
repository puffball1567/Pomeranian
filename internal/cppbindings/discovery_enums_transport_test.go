package cppbindings

import (
	"bytes"
	"encoding/json"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestEnumDiscoveryTargetRepresentations(t *testing.T) {
	// These are declaration-transport models, not cross-target executions.
	for _, model := range []string{"ilp32", "lp64", "llp64"} {
		t.Run(model, func(t *testing.T) {
			root := discoveryASTFixture()
			p := discoveryTestPlan()
			p.Functions = nil
			probes := &root.Inner[0]
			if model == "lp64" {
				probes.Inner[6].Type.Desugared = "long"
				probes.Inner[7].Type.Desugared = "unsigned long"
			}
			for i, s := range discoveryScalars[:8] {
				name := "Enum" + s.name
				n := discoveryNode{Kind: "EnumDecl", Name: name, EnumTag: "class", EnumBase: discoveryType{Qual: s.native, Desugared: probes.Inner[i].Type.Desugared}, Inner: []discoveryNode{{Kind: "EnumConstantDecl", Name: "Item"}}}
				root.Inner = append(root.Inner, n)
				p.Functions = append(p.Functions, enumSelection(name, name+"::Item"))
			}
			b, _ := json.Marshal(root)
			out, err := GenerateDiscoveredCatalog(bytes.NewReader(b), p)
			if err != nil {
				t.Fatal(err)
			}
			c, err := Decode(bytes.NewReader(out))
			if err != nil {
				t.Fatal(err)
			}
			var names []Selection
			for _, s := range p.Functions {
				names = append(names, Selection{Name: s.Name})
			}
			f, err := c.Resolve([]Import{{Library: p.Library, Names: names}}, nil)
			if err != nil {
				t.Fatal(err)
			}
			for i, s := range discoveryScalars[:8] {
				if f[i].Result != kir.NativeEnumType(p.Header, "Enum"+s.name, s.typ) {
					t.Fatal("target enum representation changed", s.name)
				}
			}
		})
	}
}

func TestEnumDiscoveryConflictingDeclarations(t *testing.T) {
	root := discoveryASTFixture()
	n := discoveryNode{Kind: "EnumDecl", Name: "Mode", EnumTag: "class", EnumBase: discoveryType{Qual: "unsigned char"}, Inner: []discoveryNode{{Kind: "EnumConstantDecl", Name: "Item"}}}
	root.Inner = append(root.Inner, n)
	n.EnumBase.Qual = "unsigned int"
	root.Inner = append(root.Inner, n)
	p := discoveryTestPlan()
	p.Functions = []DiscoverySelection{enumSelection("Item", "Mode::Item")}
	b, _ := json.Marshal(root)
	if out, err := GenerateDiscoveredCatalog(bytes.NewReader(b), p); err == nil || len(out) != 0 {
		t.Fatal("conflicting enum identities accepted")
	}
}
