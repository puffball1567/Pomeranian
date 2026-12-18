package cppbindings

import (
	"context"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestAutomaticEnumNamespaceAliasExports(t *testing.T) {
	if _, err := exec.LookPath("clang++"); err != nil {
		t.Skip("Clang unavailable")
	}
	dir := filepath.Join("..", "cppfrontendtest", "testdata", "automatic_enum_alias_exports")
	options := DiscoveryOptions{IncludeDirs: []string{dir}}
	for _, tc := range []struct{ scope, header string }{
		{"schema", "types.hpp"}, {"surface", "api.hpp"}, {"surface::v2", "api.hpp"}, {"service", "api.hpp"},
	} {
		t.Run(tc.scope, func(t *testing.T) {
			catalog, err := WithAutomatic(context.Background(), nil, []AutomaticHeader{{
				Name: "api", Header: tc.header, Namespace: tc.scope, TrustReason: "Reviewed enum aliases.",
			}}, []ImportRequest{{"api", "Current"}, {"api", "Historical"}}, options)
			if err != nil {
				t.Fatal(err)
			}
			want := kir.NativeEnumType(tc.header, "engine::v1::State", kir.TypeU16)
			for _, name := range []string{"Current", "Historical"} {
				binding := catalog.enumTypes["api"][name]
				if binding.typ != want || !slices.Equal(binding.members, []string{"Waiting", "Running"}) {
					t.Fatalf("%s did not resolve to the original enum: %+v", name, binding)
				}
			}
		})
	}
	data, err := Discover(context.Background(), DiscoveryPlan{Version: 1, Library: "api", Header: "api.hpp",
		Functions: []DiscoverySelection{{Name: "Running", Symbol: "service::Historical::Running", Kind: "enum-member", TrustReason: "Reviewed enum alias."}},
	}, options)
	if err != nil || !strings.Contains(string(data), `"symbol": "engine::v1::State::Running"`) {
		t.Fatalf("explicit enumerator selection through the exported typedef: %s (%v)", data, err)
	}
}
