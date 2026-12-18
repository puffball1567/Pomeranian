package cppbindings

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestDiscoveryDefaultConstructors(t *testing.T) {
	dir := t.TempDir()
	const header = `
namespace provider { inline namespace v1 {
struct Base { Base() noexcept = default; explicit Base(int x) noexcept : number(x) {} int number = 3; };
struct Throwing { Throwing() noexcept(false) {} };
struct Deleted { Deleted() = delete; };
struct Inaccessible { private: Inaccessible() noexcept = default; };
}}
namespace implementation {
struct Plain { int field; };
inline Plain materialized;
struct Derived : provider::Base { using Base::Base; };
using Handle = Derived;
struct Defaulted { Defaulted() = default; provider::Base member; };
struct WithThrowingMember { provider::Throwing member; };
struct WithDeletedMember { provider::Deleted member; };
struct WithInaccessibleBase : provider::Inaccessible {};
struct WithReference { int& member; };
struct Arguments { explicit Arguments(int = 5) noexcept {} };
struct Required { explicit Required(int) noexcept {} };
struct Private { private: Private() = default; };
struct Outer { private: struct Hidden {}; };
}
namespace api = implementation;
`
	if err := os.WriteFile(filepath.Join(dir, "defaults.hpp"), []byte(header), 0600); err != nil {
		t.Fatal(err)
	}
	selectDefault := func(name, symbol string) DiscoverySelection {
		s := nestedDiscoverySelection(name, symbol)
		s.Signature = &DiscoverySignature{Parameters: []kir.Type{}, Result: kir.TypeVoid}
		return s
	}
	plan := DiscoveryPlan{Version: 1, Library: "defaults", Header: "defaults.hpp", Functions: []DiscoverySelection{
		selectDefault("Plain", "api::Plain::Plain"),
		selectDefault("Derived", "api::Handle::Handle"),
		selectDefault("Defaulted", "api::Defaulted::Defaulted"),
	}}
	ctx := context.Background()
	opts := DiscoveryOptions{IncludeDirs: []string{dir}}
	raw, err := Discover(ctx, plan, opts)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	for _, selected := range plan.Functions {
		f := catalog.libraries["defaults"][selected.Name]
		want := "implementation::" + selected.Name
		if f.Result != kir.NativeObjectType(plan.Header, want) || f.ForeignCPP == nil ||
			f.ForeignCPP.ObjectOperation != "constructor" || f.ForeignCPP.Symbol != want ||
			!f.ForeignCPP.NoEscape || len(f.Parameters) != 0 {
			t.Fatalf("%s: invalid default owner binding: %+v", selected.Name, f)
		}
	}
	for _, tc := range []struct{ symbol, want string }{
		{"api::WithThrowingMember::WithThrowingMember", "is_nothrow_constructible"},
		{"api::WithDeletedMember::WithDeletedMember", "is_nothrow_constructible"},
		{"api::WithInaccessibleBase::WithInaccessibleBase", "is_nothrow_constructible"},
		{"api::WithReference::WithReference", "is_nothrow_constructible"},
		{"api::Arguments::Arguments", "no declaration matches"},
		{"api::Required::Required", "no declaration matches"},
		{"api::Private::Private", "not public"},
		{"api::Outer::Hidden::Hidden", "private member"},
	} {
		t.Run(tc.symbol, func(t *testing.T) {
			plan.Functions = []DiscoverySelection{selectDefault("Rejected", tc.symbol)}
			if out, err := Discover(ctx, plan, opts); len(out) != 0 || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q without a catalog: %q (%v)", tc.want, out, err)
			}
		})
	}
	plan.Functions = []DiscoverySelection{nestedDiscoverySelection("Implicit", "api::Plain::Plain")}
	if out, err := Discover(ctx, plan, opts); len(out) != 0 || err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("implicit default selected without an explicit signature: %q (%v)", out, err)
	}
}

func TestDiscoveryDefaultConstructorsRequireLiveVerification(t *testing.T) {
	root := discoveryASTFixture()
	implicit := &discoveryRecordDefinition{}
	implicit.DefaultConstructor.NeedsImplicit = true
	root.Inner = append(root.Inner,
		discoveryNode{Kind: "CXXRecordDecl", Tag: "struct", Name: "Implicit", Complete: true, Definition: implicit},
		discoveryNode{Kind: "CXXRecordDecl", Tag: "struct", Name: "Defaulted", Complete: true, Inner: []discoveryNode{
			{Kind: "CXXConstructorDecl", Name: "Defaulted", Defaulted: "default", Type: discoveryType{Qual: "void ()"}},
		}},
	)
	ast, err := json.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, owner := range []string{"Implicit", "Defaulted"} {
		s := nestedDiscoverySelection("Create", owner+"::"+owner)
		s.Signature = &DiscoverySignature{Parameters: []kir.Type{}, Result: kir.TypeVoid}
		plan := DiscoveryPlan{Version: 1, Header: "defaults.hpp", Library: "defaults", Functions: []DiscoverySelection{s}}
		if out, err := GenerateDiscoveredCatalog(bytes.NewReader(ast), plan); len(out) != 0 || err == nil {
			t.Fatalf("%s produced an unchecked catalog: %q (%v)", owner, out, err)
		}
	}
}
