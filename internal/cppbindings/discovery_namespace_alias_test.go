package cppbindings

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestNamespaceAliasDiscovery(t *testing.T) {
	if _, err := exec.LookPath("clang++"); err != nil {
		t.Skip("Clang unavailable")
	}
	dir := filepath.Join("..", "cppfrontendtest", "testdata", "automatic_namespace_aliases")
	options := DiscoveryOptions{IncludeDirs: []string{dir}}
	want := kir.NativeEnumType("api.hpp", "engine::v1::control::Mode", kir.TypeU16)
	for _, scope := range []string{"short_engine::control", "api", "facade::exposed", "facade::v2::exposed"} {
		t.Run(scope, func(t *testing.T) {
			catalog, err := WithAutomatic(context.Background(), nil, []AutomaticHeader{{
				Name: "sdk", Header: "api.hpp", Namespace: scope, TrustReason: "Reviewed API.",
			}}, []ImportRequest{{"sdk", "State"}, {"sdk", "next"}}, options)
			if err != nil {
				t.Fatal(err)
			}
			state := catalog.enumTypes["sdk"]["State"]
			next := catalog.libraries["sdk"]["next"]
			if state.typ != want || !slices.Equal(state.members, []string{"Waiting", "Running"}) ||
				next.Result != want || len(next.Parameters) != 1 || next.Parameters[0].Type != want || next.ForeignCPP.Symbol != scope+"::next" {
				t.Fatalf("alias lost the native identity or public name: %+v %+v", state, next)
			}
		})
	}
	data, err := Discover(context.Background(), DiscoveryPlan{Version: 1, Library: "sdk", Header: "api.hpp", Functions: []DiscoverySelection{
		{Name: "selected", Symbol: "facade::exposed::code", TrustReason: "Reviewed overload.",
			Signature: &DiscoverySignature{Parameters: []kir.Type{kir.TypeU16}, Result: kir.TypeU16}},
		{Name: "running", Symbol: "facade::exposed::State::Running", Kind: "enum-member", TrustReason: "Reviewed enumerator."},
		{Name: "status", Symbol: "tools::Monitor::status", TrustReason: "Reviewed static function."},
	}}, options)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	functions := catalog.libraries["sdk"]
	if functions["selected"].ForeignCPP.Symbol != "facade::exposed::code" ||
		functions["running"].ForeignCPP.Symbol != "engine::v1::control::Mode::Running" || functions["running"].Result != want ||
		functions["status"].ForeignCPP.Symbol != "tools::Monitor::status" {
		t.Fatalf("explicit alias bindings lost their targets: %s", data)
	}
	for _, tc := range []struct{ name, want string }{
		{"code", "overloaded declaration requires an explicit signature selection"},
		{"missing", "resolve exposed C++ name api::missing"},
	} {
		catalog, err := WithAutomatic(context.Background(), nil, []AutomaticHeader{{
			Name: "sdk", Header: "api.hpp", Namespace: "api", TrustReason: "Reviewed API.",
		}}, []ImportRequest{{"sdk", tc.name}}, options)
		if err == nil || catalog != nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("expected %q, got %v (%v)", tc.want, catalog, err)
		}
	}
}
