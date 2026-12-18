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

func TestDiscoveryClassUsingMethods(t *testing.T) {
	dir := t.TempDir()
	const header = `#include <cstdint>
namespace provider { inline namespace v2 {
struct Base {
 std::uint64_t read() const & noexcept {return 42;}
 std::uint16_t pick(std::uint16_t x) noexcept {return x;}
 std::uint64_t pick(std::uint64_t x) noexcept {return x;}
 static std::uint64_t status() noexcept {return 11;}
 template<class T> constexpr T pick(T x, T) noexcept {return x;}
protected:
 std::uint64_t protected_read() const & noexcept {return 7;}
};
} using Public = Base;}
namespace api {
struct Base {std::uint64_t status() const noexcept {return 0;}};
struct Mid : provider::Public {
 using Parent = provider::Public;
 using Base::read;
 using Parent::pick;
};
struct Other {std::uint64_t read() const & noexcept {return 1;}};
struct Final : Mid, Other {
 using Mid::read, Mid::pick;
 std::uint64_t pick(std::uint64_t x) noexcept {return x+1;}
 using provider::Public::status;
 using provider::Public::protected_read;
};
struct Leaf : Final {};
struct Injected : Mid {using Base::status;};
class Private : public provider::Public { using provider::Public::read; };
struct PrivateBase : private provider::Public { using provider::Public::read; };
}
namespace exported = api;
`
	if err := os.WriteFile(filepath.Join(dir, "using.hpp"), []byte(header), 0600); err != nil {
		t.Fatal(err)
	}
	pick16 := nestedDiscoverySelection("PickSmall", "exported::Final::pick")
	pick16.Signature = &DiscoverySignature{Parameters: []kir.Type{kir.TypeU16}, Result: kir.TypeU16}
	pick64 := nestedDiscoverySelection("PickLarge", "exported::Final::pick")
	pick64.Signature = &DiscoverySignature{Parameters: []kir.Type{kir.TypeU64}, Result: kir.TypeU64}
	plan := DiscoveryPlan{Version: 1, Library: "native", Header: "using.hpp", Functions: []DiscoverySelection{
		nestedDiscoverySelection("Read", "exported::Final::read"),
		nestedDiscoverySelection("LeafRead", "exported::Leaf::read"),
		nestedDiscoverySelection("ProtectedRead", "exported::Final::protected_read"),
		pick16, pick64,
		{Name: "Status", Symbol: "exported::Final::status", TrustReason: "Reviewed static scalar result."},
		{Name: "InjectedStatus", Symbol: "exported::Injected::status", TrustReason: "Reviewed static result through the injected base name."},
	}}
	ctx := context.Background()
	opts := DiscoveryOptions{IncludeDirs: []string{dir}}
	data, err := Discover(ctx, plan, opts)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	functions := catalog.libraries["native"]
	for _, name := range []string{"Read", "LeafRead", "ProtectedRead", "PickSmall"} {
		f := functions[name]
		class := "api::Final"
		if name == "LeafRead" {
			class = "api::Leaf"
		}
		if f.ForeignCPP.DeclaringClass != "provider::v2::Base" || f.Parameters[0].Type != kir.NativeObjectType("using.hpp", class) {
			t.Fatalf("%s has incorrect declaring class or owner: %+v", name, f)
		}
	}
	if got := functions["PickLarge"]; got.ForeignCPP.DeclaringClass != "" || got.Result != kir.TypeU64 {
		t.Fatalf("direct overload did not hide its matching shadow: %+v", got)
	}
	if got := functions["Status"]; got.ForeignCPP.Symbol != "api::Final::status" || len(got.Parameters) != 0 {
		t.Fatalf("re-exported static call has a receiver: %+v", got)
	}
	if got := functions["InjectedStatus"]; got.ForeignCPP.Symbol != "api::Injected::status" || len(got.Parameters) != 0 {
		t.Fatalf("indirect injected base resolved to the enclosing class of the same name: %+v", got)
	}
	for _, item := range []struct{ symbol, want string }{
		{"exported::Final::pick", "overloaded declaration"},
		{"exported::Private::read", "not public"},
		{"exported::PrivateBase::read", "accessible unambiguous base"},
	} {
		t.Run(item.symbol, func(t *testing.T) {
			plan.Functions = []DiscoverySelection{nestedDiscoverySelection("Rejected", item.symbol)}
			out, err := Discover(ctx, plan, opts)
			if len(out) != 0 || err == nil || !strings.Contains(err.Error(), item.want) {
				t.Fatalf("unexpected selection: %s (%v)", out, err)
			}
		})
	}
}
