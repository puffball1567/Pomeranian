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

func TestAutomaticNamespaceEnumUsing(t *testing.T) {
	if _, err := exec.LookPath("clang++"); err != nil {
		t.Skip("Clang unavailable")
	}
	dir := filepath.Join("..", "cppfrontendtest", "testdata", "automatic_enum_using")
	options := DiscoveryOptions{IncludeDirs: []string{dir}}
	for _, scope := range []string{"facade", "facade::api", "service"} {
		t.Run(scope, func(t *testing.T) {
			catalog, err := WithAutomatic(context.Background(), nil,
				[]AutomaticHeader{{Name: "api", Header: "api.hpp", Namespace: scope, TrustReason: "Reviewed enum API."}},
				[]ImportRequest{{Library: "api", Name: "Mode"}}, options)
			if err != nil {
				t.Fatal(err)
			}
			binding := catalog.enumTypes["api"]["Mode"]
			want := kir.NativeEnumType("api.hpp", "model::v1::Mode", kir.TypeU16)
			if binding.typ != want || !slices.Equal(binding.members, []string{"Idle", "Ready"}) {
				t.Fatalf("wrong declaration or enumerators: %+v", binding)
			}
		})
	}
	catalog, err := Discover(context.Background(), DiscoveryPlan{Version: 1, Library: "api", Header: "api.hpp",
		Functions: []DiscoverySelection{{Name: "Ready", Symbol: "service::Mode::Ready", Kind: "enum-member", TrustReason: "Reviewed enum API."}}}, options)
	if err != nil || !strings.Contains(string(catalog), `"symbol": "model::v1::Mode::Ready"`) {
		t.Fatalf("explicit enumerator through re-export: %s, %v", catalog, err)
	}
}
