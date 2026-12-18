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

func TestDiscoveryInheritedMemberOperators(t *testing.T) {
	dir := t.TempDir()
	const header = `#include <cstdint>
namespace provider { inline namespace v2 {
struct Base {
 std::uint64_t operator+(std::uint16_t x) const & noexcept {return x;}
 std::uint64_t operator+(std::uint64_t x) const & noexcept {return x;}
 std::uint64_t operator()(std::uint64_t x) && noexcept {return x;}
 std::uint64_t operator=(std::uint64_t x) & noexcept {return x;}
 std::uint64_t operator-(std::uint64_t) const noexcept = delete;
 std::uint64_t operator~() const noexcept(false) {return 0;}
protected:
 std::uint64_t operator[](std::uint16_t x) const & noexcept {return x;}
};
} using Public = Base; }
namespace implementation {
struct Mid : provider::Public {
 using Parent = provider::Public;
 using Parent::operator[];
};
struct Other {std::uint64_t operator[](std::uint16_t x) const & noexcept {return x+3;}};
struct Owner : Mid, Other { using Mid::operator[]; };
using View = Owner;
struct Ambiguous : Mid, Other {};
struct Private : private provider::Public {};
struct Hidden : provider::Public {
 std::uint64_t operator+(std::uint64_t x) const & noexcept {return x+1;}
};
struct Mixed : provider::Public {
 using Base::operator+;
 std::uint64_t operator+(std::uint64_t x) const & noexcept {return x+1;}
};
struct Assignable : provider::Public {using Base::operator=;};
struct Left : virtual Mid {};
struct Right : virtual Mid {};
struct Shared : Left, Right {};
struct RepeatedLeft : provider::Public {};
struct RepeatedRight : provider::Public {};
struct Repeated : RepeatedLeft, RepeatedRight {};
}
namespace api = implementation;
`
	if err := os.WriteFile(filepath.Join(dir, "operators.hpp"), []byte(header), 0600); err != nil {
		t.Fatal(err)
	}
	selectOperator := func(name, symbol string, parameter kir.Type) DiscoverySelection {
		s := nestedDiscoverySelection(name, symbol)
		s.Signature = &DiscoverySignature{Parameters: []kir.Type{parameter}, Result: kir.TypeU64}
		return s
	}
	plan := DiscoveryPlan{Version: 1, Library: "operators", Header: "operators.hpp", Functions: []DiscoverySelection{
		selectOperator("ReadIndex", "api::View::operator[]", kir.TypeU16),
		selectOperator("SumSmall", "api::Mixed::operator+", kir.TypeU16),
		selectOperator("SumWide", "api::Mixed::operator+", kir.TypeU64),
		selectOperator("Invoke", "api::Owner::operator()", kir.TypeU64),
		selectOperator("Assign", "api::Assignable::operator=", kir.TypeU64),
		selectOperator("AddShared", "api::Shared::operator+", kir.TypeU16),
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
	for _, want := range []struct {
		name, owner, declaring string
		ownership              kir.OwnershipMode
	}{
		{"ReadIndex", "Owner", "provider::v2::Base", kir.OwnershipBorrow},
		{"SumSmall", "Mixed", "provider::v2::Base", kir.OwnershipBorrow},
		{"SumWide", "Mixed", "", kir.OwnershipBorrow},
		{"Invoke", "Owner", "provider::v2::Base", kir.OwnershipConsume},
		{"Assign", "Assignable", "provider::v2::Base", kir.OwnershipBorrowMut},
		{"AddShared", "Shared", "provider::v2::Base", kir.OwnershipBorrow},
	} {
		f := catalog.libraries["operators"][want.name]
		if f.ForeignCPP == nil || f.ForeignCPP.DeclaringClass != want.declaring ||
			len(f.Parameters) != 2 || f.Parameters[0].Ownership != want.ownership ||
			f.Parameters[0].Type != kir.NativeObjectType(plan.Header, "implementation::"+want.owner) {
			t.Fatalf("%s has incorrect operator receiver: %+v", want.name, f)
		}
	}
	for _, tc := range []struct{ symbol, diagnostic string }{
		{"api::Owner::operator+", "overloaded declaration"},
		{"api::Ambiguous::operator[]", "ambiguous inherited native member"},
		{"api::Private::operator()", "not public"},
		{"api::Repeated::operator()", "ambiguous base"},
		{"api::Owner::operator=", "not found"},
		{"api::Owner::operator-", "deleted"},
		{"api::Owner::operator~", "noexcept(false)"},
	} {
		t.Run(tc.symbol, func(t *testing.T) {
			plan.Functions = []DiscoverySelection{nestedDiscoverySelection("Rejected", tc.symbol)}
			if out, err := Discover(ctx, plan, opts); len(out) != 0 || err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
				t.Fatalf("expected %q without a catalog: %q (%v)", tc.diagnostic, out, err)
			}
		})
	}
	plan.Functions = []DiscoverySelection{selectOperator("Hidden", "api::Hidden::operator+", kir.TypeU16)}
	if out, err := Discover(ctx, plan, opts); len(out) != 0 || err == nil || !strings.Contains(err.Error(), "no declaration matches") {
		t.Fatalf("hidden base operator exposed: %q (%v)", out, err)
	}
}
