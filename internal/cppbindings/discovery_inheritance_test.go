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

func TestDiscoveryInheritedMethods(t *testing.T) {
	dir := t.TempDir()
	header := `#include <cstdint>
namespace provider {inline namespace v1 {
struct Base {
 std::uint64_t read() const & noexcept {return 42;}
 std::uint16_t select(std::uint16_t x) const noexcept {return x;}
 std::uint64_t select(std::uint64_t x) const noexcept {return x+1;}
 static std::uint64_t scale(std::uint64_t x) noexcept {return x*2;}
 std::uint64_t take() && noexcept {return 42;}
private:
 std::uint64_t hidden() const noexcept {return 0;}
};
} using Public=Base;}
namespace bridge {struct Intermediate : provider::Public {};}
namespace neighbor {
struct Unrelated {};
struct Conflicting {std::uint64_t read() const noexcept {return 13;}};
struct Label {enum {read = 7};};
}
namespace impl {
struct Leaf : bridge::Intermediate {};
struct Virtual : virtual provider::Public {};
struct Private : private provider::Public {};
struct Multiple : neighbor::Unrelated, provider::Public {};
struct Ambiguous : provider::Public, neighbor::Conflicting {};
struct NonpublicConflict : private neighbor::Conflicting, public provider::Public {};
struct EnumConflict : public provider::Public, private neighbor::Label {};
struct VirtualLeft : virtual provider::Public {};
struct VirtualRight : virtual provider::Public {};
struct VirtualDiamond : private VirtualLeft, public VirtualRight {};
struct NonvirtualLeft : provider::Public {};
struct NonvirtualRight : provider::Public {};
struct NonvirtualDiamond : NonvirtualLeft, NonvirtualRight {};
struct Hides : provider::Public {int read;};
struct Reexports : provider::Public {using provider::Public::read;};
struct Mixed : provider::Public {
 using provider::Public::select;
 std::uint32_t select(std::uint32_t x) const noexcept {return x;}
};
struct InheritsMixed : Mixed {};
}
namespace api = impl;
`
	if err := os.WriteFile(filepath.Join(dir, "inherited.hpp"), []byte(header), 0600); err != nil {
		t.Fatal(err)
	}
	overload := nestedDiscoverySelection("Select", "api::Leaf::select")
	overload.Signature = &DiscoverySignature{Parameters: []kir.Type{kir.TypeU16}, Result: kir.TypeU16}
	plan := DiscoveryPlan{Version: 1, Header: "inherited.hpp", Library: "classes", Functions: []DiscoverySelection{
		nestedDiscoverySelection("Read", "api::Leaf::read"),
		overload,
		nestedDiscoverySelection("Take", "api::Virtual::take"),
		{Name: "Scale", Symbol: "api::Leaf::scale", TrustReason: "Reviewed by-value static method."},
		nestedDiscoverySelection("ReadMultiple", "api::Multiple::read"),
		nestedDiscoverySelection("ReadDiamond", "api::VirtualDiamond::read"),
		nestedDiscoverySelection("ReadReexport", "api::Reexports::read"),
		{Name: "ScaleDiamond", Symbol: "api::NonvirtualDiamond::scale", TrustReason: "Reviewed inherited static method."},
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
	f := catalog.libraries["classes"]
	leaf := kir.NativeObjectType("inherited.hpp", "impl::Leaf")
	virtual := kir.NativeObjectType("inherited.hpp", "impl::Virtual")
	for _, name := range []string{"Read", "Select", "Take", "ReadMultiple", "ReadDiamond", "ReadReexport"} {
		if got := f[name].ForeignCPP.DeclaringClass; got != "provider::v1::Base" {
			t.Fatalf("%s has declaring class %q", name, got)
		}
	}
	if read, selectOverload, take := f["Read"], f["Select"], f["Take"]; read.Parameters[0].Type != leaf ||
		read.Parameters[0].Ownership != kir.OwnershipBorrow || read.ForeignCPP.ReceiverQualifier != "&" ||
		selectOverload.Parameters[1].Type != kir.TypeU16 ||
		take.Parameters[0].Type != virtual || take.Parameters[0].Ownership != kir.OwnershipConsume ||
		take.ForeignCPP.ReceiverQualifier != "&&" {
		t.Fatalf("inherited receiver contracts: %+v", f)
	}
	if scale := f["Scale"]; scale.ForeignCPP.Symbol != "impl::Leaf::scale" ||
		scale.ForeignCPP.DeclaringClass != "" || len(scale.Parameters) != 1 {
		t.Fatalf("inherited static method acquired an instance receiver: %+v", scale)
	}
	for name, owner := range map[string]string{"ReadMultiple": "impl::Multiple", "ReadDiamond": "impl::VirtualDiamond"} {
		if got := f[name].Parameters[0].Type; got != kir.NativeObjectType("inherited.hpp", owner) {
			t.Fatalf("%s receiver type is %s", name, got)
		}
	}
	if scale := f["ScaleDiamond"]; scale.ForeignCPP.Symbol != "impl::NonvirtualDiamond::scale" ||
		scale.ForeignCPP.DeclaringClass != "" || len(scale.Parameters) != 1 {
		t.Fatalf("repeated static declaration: %+v", scale)
	}
	for _, item := range []struct{ symbol, want string }{
		{"api::Leaf::select", "overloaded declaration"},
		{"api::Leaf::hidden", "not public"},
		{"api::Private::read", "not public"},
		{"api::Ambiguous::read", "ambiguous inherited native member"},
		{"api::NonpublicConflict::read", "ambiguous inherited native member"},
		{"api::EnumConflict::read", "ambiguous inherited native member"},
		{"api::NonvirtualDiamond::read", "ambiguous base"},
		{"api::Hides::read", "not found"},
		{"api::InheritsMixed::select", "overloaded declaration"},
	} {
		t.Run(item.symbol, func(t *testing.T) {
			plan.Functions = []DiscoverySelection{nestedDiscoverySelection("Selected", item.symbol)}
			raw, err := Discover(ctx, plan, opts)
			if len(raw) != 0 || err == nil || !strings.Contains(err.Error(), item.want) {
				t.Fatalf("ineligible inherited selection produced %s (%v)", raw, err)
			}
		})
	}
}
