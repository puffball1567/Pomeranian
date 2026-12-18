package cppbindings

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestDiscoveryInheritedConstructors(t *testing.T) {
	dir := t.TempDir()
	const header = `#include <cstdint>
namespace provider { inline namespace v2 {
struct Base {
 using Small = std::uint16_t;
 explicit Base(Small) noexcept {}
 explicit Base(std::uint64_t) noexcept {}
 explicit Base(std::uint32_t, std::uint32_t = 2) noexcept {}
 explicit Base(std::int32_t) noexcept = delete;
 explicit Base(bool) noexcept(false) {}
protected:
 explicit Base(std::int16_t) noexcept {}
};
}}
namespace impl {
struct Mid : provider::Base {
 using Parent = provider::Base;
 using Parent::Parent;
};
class Owner : public Mid {
 using Mid::Mid;
public:
 explicit Owner(std::uint64_t n) noexcept : Mid(n) {}
};
using Handle = Owner;
struct ThrowingMember {ThrowingMember() noexcept(false) {}};
struct Throwing : provider::Base {using Base::Base; ThrowingMember member;};
struct NoUsing : provider::Base {};
struct NullaryBase {NullaryBase() noexcept = default;};
struct Nullary : NullaryBase {using NullaryBase::NullaryBase;};
struct First {
 First() noexcept = default;
 explicit First(std::uint16_t, const std::uint64_t&) noexcept {}
};
struct Second {
 Second() noexcept = default;
 explicit Second(std::uint64_t) noexcept {}
};
struct Multiple : First, Second {using First::First; using Second::Second;};
struct Other {
 Other() noexcept = default;
 explicit Other(std::uint64_t) noexcept {}
};
struct Ambiguous : Second, Other {using Second::Second; using Other::Other;};
}
namespace api = impl;
`
	if err := os.WriteFile(filepath.Join(dir, "constructors.hpp"), []byte(header), 0600); err != nil {
		t.Fatal(err)
	}
	selectConstructor := func(name, symbol string, params ...kir.Type) DiscoverySelection {
		selection := nestedDiscoverySelection(name, symbol)
		selection.Signature = &DiscoverySignature{Parameters: params, Result: kir.TypeVoid}
		return selection
	}
	plan := DiscoveryPlan{Version: 1, Library: "native", Header: "constructors.hpp", Functions: []DiscoverySelection{
		selectConstructor("Small", "api::Owner::Owner", kir.TypeU16),
		selectConstructor("Wide", "api::Handle::Handle", kir.TypeU64),
		selectConstructor("Pair", "api::Handle::Owner", kir.TypeU32, kir.TypeU32),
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
	want := kir.NativeObjectType("constructors.hpp", "impl::Owner")
	for _, selection := range plan.Functions {
		f := catalog.libraries["native"][selection.Name]
		if f.Result != want || f.ForeignCPP == nil || f.ForeignCPP.ObjectOperation != "constructor" ||
			f.ForeignCPP.Symbol != "impl::Owner" || !f.ForeignCPP.NoEscape || len(f.Parameters) != len(selection.Signature.Parameters) {
			t.Fatalf("selection does not construct the derived owner with its full signature: %+v", f)
		}
		for i, typ := range selection.Signature.Parameters {
			if f.Parameters[i].Type != typ {
				t.Fatalf("parameter %d has type %s, want %s", i, f.Parameters[i].Type, typ)
			}
		}
	}

	withReference := selectConstructor("Borrowed", "api::Multiple::Multiple", kir.TypeU16, kir.TypeU64)
	withReference.Signature.ParameterPassing = []string{"value", "const-ref"}
	plan.Functions = []DiscoverySelection{withReference, selectConstructor("OtherBase", "api::Multiple::Multiple", kir.TypeU64)}
	raw, err = Discover(ctx, plan, opts)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err = Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	want = kir.NativeObjectType("constructors.hpp", "impl::Multiple")
	borrowed := catalog.libraries["native"]["Borrowed"]
	if borrowed.Result != want || strings.Join(borrowed.ForeignCPP.ParameterPassing, ",") != "value,const-ref" ||
		catalog.libraries["native"]["OtherBase"].Result != want {
		t.Fatalf("multi-base construction did not retain its owner or reference mode: %+v", catalog.libraries["native"])
	}

	for _, tc := range []struct {
		name, symbol, want string
		params             []kir.Type
	}{
		{"protected", "api::Owner::Owner", "not public", []kir.Type{kir.TypeI16}},
		{"deleted", "api::Owner::Owner", "deleted", []kir.Type{kir.TypeI32}},
		{"throwing-base", "api::Owner::Owner", "noexcept(false)", []kir.Type{kir.TypeBool}},
		{"omitted-default", "api::Owner::Owner", "no supported matching declaration", []kir.Type{kir.TypeU32}},
		{"throwing-member", "api::Throwing::Throwing", "is_nothrow_constructible", []kir.Type{kir.TypeU16}},
		{"ordinary-inheritance", "api::NoUsing::NoUsing", "not found", []kir.Type{kir.TypeU16}},
		{"implicit-default", "api::Nullary::Nullary", "not found", nil},
		{"multiple-ambiguous", "api::Ambiguous::Ambiguous", "signature is ambiguous", []kir.Type{kir.TypeU64}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan.Functions = []DiscoverySelection{selectConstructor("Rejected", tc.symbol, tc.params...)}
			out, err := Discover(ctx, plan, opts)
			if len(out) != 0 || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q without a catalog: %s (%v)", tc.want, out, err)
			}
		})
	}
	plan.Functions = []DiscoverySelection{nestedDiscoverySelection("Unspecified", "api::Owner::Owner")}
	if out, err := Discover(ctx, plan, opts); len(out) != 0 || err == nil || !strings.Contains(err.Error(), "overloaded declaration") {
		t.Fatalf("inherited overloads accepted without a signature: %s (%v)", out, err)
	}
}
