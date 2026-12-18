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

func TestDiscoveryInheritedScalarConversions(t *testing.T) {
	dir := t.TempDir()
	const header = `#include <cstdint>
namespace provider { inline namespace v1 {
struct Base {
 using Target = std::uint64_t;
 explicit operator Target() const & noexcept { return 42; }
 explicit operator Target() & noexcept { return 43; }
 explicit operator std::uint16_t() && noexcept { return 44; }
 explicit operator float() const noexcept(false) { return 45.0f; }
 explicit operator std::uint8_t() const noexcept = delete;
protected:
 explicit operator bool() const & noexcept { return true; }
};
}}
namespace implementation {
struct Other { explicit operator double() const & noexcept { return 9.0; } };
struct Left : provider::Base { using Parent = provider::Base; };
struct Derived : Left, Other {};
using Handle = Derived;
struct Competing { explicit operator std::uint64_t() const & noexcept { return 3; } };
struct Ambiguous : Left, Competing {};
struct Private : private Left {};
struct Hidden : Derived { explicit operator Target() & noexcept { return 6; } };
struct Reexport : Left {
 using Left::operator bool;
 using Left::operator Target;
};
struct FromReexport : Reexport {
 using Reexport::operator bool;
};
struct VirtualLeft : virtual Reexport {};
struct VirtualRight : virtual Reexport {};
struct VirtualDiamond : VirtualLeft, VirtualRight {};
struct Second : provider::Base {};
struct Repeated : Left, Second {};
}
namespace api = implementation;
`
	if err := os.WriteFile(filepath.Join(dir, "conversions.hpp"), []byte(header), 0600); err != nil {
		t.Fatal(err)
	}
	selection := func(name, symbol string, result kir.Type, receiver, qualifier string) DiscoverySelection {
		s := nestedDiscoverySelection(name, symbol)
		s.Signature = &DiscoverySignature{Parameters: []kir.Type{}, Result: result, Receiver: receiver, ReceiverQualifier: qualifier}
		return s
	}
	plan := DiscoveryPlan{Version: 1, Library: "conversions", Header: "conversions.hpp", Functions: []DiscoverySelection{
		selection("Read", "api::Handle::operator std::uint64_t", kir.TypeU64, "const", "&"),
		selection("Mutate", "api::Derived::operator std::uint64_t", kir.TypeU64, "mutable", "&"),
		selection("Take", "api::Derived::operator std::uint16_t", kir.TypeU16, "mutable", "&&"),
		selection("Other", "api::Derived::operator double", kir.TypeF64, "const", "&"),
		selection("Truth", "api::FromReexport::operator bool", kir.TypeBool, "const", "&"),
		selection("Diamond", "api::VirtualDiamond::operator bool", kir.TypeBool, "const", "&"),
		selection("Local", "api::Hidden::operator std::uint64_t", kir.TypeU64, "mutable", "&"),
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
		name, owner, base string
		mode              kir.OwnershipMode
	}{
		{"Read", "Derived", "provider::v1::Base", kir.OwnershipBorrow},
		{"Mutate", "Derived", "provider::v1::Base", kir.OwnershipBorrowMut},
		{"Take", "Derived", "provider::v1::Base", kir.OwnershipConsume},
		{"Other", "Derived", "implementation::Other", kir.OwnershipBorrow},
		{"Truth", "FromReexport", "provider::v1::Base", kir.OwnershipBorrow},
		{"Diamond", "VirtualDiamond", "provider::v1::Base", kir.OwnershipBorrow},
		{"Local", "Hidden", "", kir.OwnershipBorrowMut},
	} {
		f := catalog.libraries["conversions"][want.name]
		if f.ForeignCPP == nil || f.ForeignCPP.DeclaringClass != want.base ||
			len(f.Parameters) != 1 || f.Parameters[0].Ownership != want.mode ||
			f.Parameters[0].Type != kir.NativeObjectType("conversions.hpp", "implementation::"+want.owner) {
			t.Fatalf("%s: incorrect native conversion receiver: %+v", want.name, f)
		}
	}
	for _, tc := range []struct{ name, symbol, diagnostic string }{
		{"overloads", "api::Derived::operator std::uint64_t", "overloaded declaration"},
		{"competing", "api::Ambiguous::operator std::uint64_t", "ambiguous inherited native member"},
		{"private base", "api::Private::operator std::uint16_t", "not public"},
		{"protected member", "api::Derived::operator bool", "not public"},
		{"repeated subobject", "api::Repeated::operator std::uint16_t", "ambiguous base"},
		{"throwing", "api::Derived::operator float", "noexcept(false)"},
		{"deleted", "api::Derived::operator std::uint8_t", "deleted"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan.Functions = []DiscoverySelection{nestedDiscoverySelection("Rejected", tc.symbol)}
			if out, err := Discover(ctx, plan, opts); len(out) != 0 || err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
				t.Fatalf("wanted %q without a catalog, got %q (%v)", tc.diagnostic, out, err)
			}
		})
	}
	plan.Functions = []DiscoverySelection{selection("Hidden", "api::Hidden::operator std::uint64_t", kir.TypeU64, "const", "&")}
	if out, err := Discover(ctx, plan, opts); len(out) != 0 || err == nil || !strings.Contains(err.Error(), "no declaration matches") {
		t.Fatalf("hidden base overload exposed: %q (%v)", out, err)
	}
}
