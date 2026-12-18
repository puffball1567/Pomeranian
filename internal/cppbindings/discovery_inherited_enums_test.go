package cppbindings

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestDiscoveryInheritedScopedEnums(t *testing.T) {
	dir := t.TempDir()
	const header = `#include <cstdint>
namespace provider { inline namespace v2 {
struct Base {
 enum class Mode : std::uint16_t { Idle=3, Ready=513 };
 using State = Mode;
protected:
 enum class Guard : std::uint16_t { Closed=0 };
};
}}
namespace implementation {
struct Derived : provider::Base {};
struct Another { enum class Mode : std::uint16_t { Elsewhere=7 }; };
struct Choice : Derived, Another { using Derived::Mode; };
struct Ambiguous : Derived, Another {};
struct Private : private provider::Base {};
struct Exposed : provider::Base { using Base::Guard; };
struct Left : provider::Base {};
struct Right : provider::Base {};
struct Repeated : Left, Right {};
struct Hidden : provider::Base { static int Mode; };
}
namespace pub { using Aliased = implementation::Choice; }
namespace api = implementation;
`
	if err := os.WriteFile(filepath.Join(dir, "enums.hpp"), []byte(header), 0600); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	opts := DiscoveryOptions{IncludeDirs: []string{dir}}
	want := kir.NativeEnumType("enums.hpp", "provider::v2::Base::Mode", kir.TypeU16)
	for _, tc := range []struct{ qualifier, name string }{
		{"implementation::Derived", "Mode"},
		{"api::Choice", "Mode"},
		{"pub::Aliased", "Mode"},
		{"api::Repeated", "Mode"},
		{"implementation::Derived", "State"},
	} {
		t.Run(tc.qualifier+"::"+tc.name, func(t *testing.T) {
			library := AutomaticHeader{Name: "modes", Header: "enums.hpp", Namespace: tc.qualifier, TrustReason: "Reviewed scoped enum."}
			catalog, err := WithAutomatic(ctx, nil, []AutomaticHeader{library}, []ImportRequest{{Library: library.Name, Name: tc.name}}, opts)
			if err != nil {
				t.Fatal(err)
			}
			binding := catalog.enumTypes[library.Name][tc.name]
			if binding.typ != want || !slices.Equal(binding.members, []string{"Idle", "Ready"}) {
				t.Fatalf("enum identity or member inventory changed: %+v", binding)
			}
		})
	}
	plan := DiscoveryPlan{Version: 1, Library: "modes", Header: "enums.hpp",
		Functions: []DiscoverySelection{enumSelection("Ready", "pub::Aliased::Mode::Ready")}}
	if raw, err := Discover(ctx, plan, opts); err != nil || !strings.Contains(string(raw), `"symbol": "provider::v2::Base::Mode::Ready"`) {
		t.Fatalf("enumerator did not resolve to the declaring enum: %q (%v)", raw, err)
	}
	for _, tc := range []struct{ qualifier, name, diagnostic string }{
		{"api::Ambiguous", "Mode", "ambiguous"},
		{"api::Private", "Mode", "private"},
		{"api::Exposed", "Guard", "native enum is not public"},
		{"implementation::Hidden", "Mode", "no type named"},
	} {
		t.Run(tc.qualifier+"::"+tc.name, func(t *testing.T) {
			library := AutomaticHeader{Name: "modes", Header: "enums.hpp", Namespace: tc.qualifier, TrustReason: "Reviewed scoped enum."}
			out, err := WithAutomatic(ctx, nil, []AutomaticHeader{library}, []ImportRequest{{Library: library.Name, Name: tc.name}}, opts)
			if out != nil || err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
				t.Fatalf("expected %q without a catalog: %v", tc.diagnostic, err)
			}
		})
	}
}
