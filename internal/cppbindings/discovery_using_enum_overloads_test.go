package cppbindings

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestDiscoveryReexportedEnumOverloadSignatures(t *testing.T) {
	dir := filepath.Join("..", "cppfrontendtest", "testdata", "native_enum_overloads")
	options := DiscoveryOptions{IncludeDirs: []string{dir}}
	ctx := context.Background()
	mode := kir.NativeEnumType("api.hpp", "enum_overload_origin::v2::Protocol::Mode", kir.TypeU16)
	selectMode := func(name, symbol, passing string) DiscoverySelection {
		sel := DiscoverySelection{Name: name, Symbol: symbol, TrustReason: "Reviewed the exact enum overload.",
			NoEscape: passing == "const-ref", Signature: &DiscoverySignature{Parameters: []kir.Type{mode}, Result: mode}}
		if passing != "" {
			sel.Signature.ParameterPassing = []string{passing}
		}
		return sel
	}
	value := selectMode("Value", "sdk::step", "value")
	reference := selectMode("Reference", "sdk::step", "const-ref")
	plan := DiscoveryPlan{Version: 1, Library: "operations", Header: "api.hpp", Functions: []DiscoverySelection{value, reference}}
	data, err := Discover(ctx, plan, options)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Value", "Reference"} {
		f := catalog.libraries["operations"][name]
		if f.Result != mode || len(f.Parameters) != 1 || f.Parameters[0].Type != mode || f.ForeignCPP == nil {
			t.Fatalf("%s lost the declaring enum's type: %+v", name, f)
		}
	}
	got := catalog.libraries["operations"]["Reference"].ForeignCPP
	if !got.NoEscape || strings.Join(got.ParameterPassing, ",") != "const-ref" {
		t.Fatalf("const reference was not preserved: %+v", got)
	}
	plan.Functions = []DiscoverySelection{selectMode("Safe", "sdk::guarded", "const-ref")}
	if data, err = Discover(ctx, plan, options); err != nil || len(data) == 0 {
		t.Fatalf("nonthrowing reference overload rejected: %v", err)
	}

	wrong := selectMode("WrongType", "sdk::step", "value")
	wrong.Signature.Parameters = []kir.Type{kir.NativeEnumType("api.hpp", "enum_overload_public::Device::Mode", kir.TypeU16)}
	badWidth := selectMode("WrongWidth", "sdk::step", "value")
	badWidth.Signature.Result = kir.NativeEnumType("api.hpp", "enum_overload_origin::v2::Protocol::Mode", kir.TypeU64)
	for _, tc := range []struct {
		name string
		plan []DiscoverySelection
		want string
	}{
		{"no passing mode", []DiscoverySelection{value, selectMode("Unspecified", "sdk::step", "")}, ""},
		{"same width unrelated enum", []DiscoverySelection{wrong}, "resolve native enum overload"},
		{"incorrect underlying type", []DiscoverySelection{badWidth}, "no declaration matches"},
		{"throwing value overload", []DiscoverySelection{selectMode("Throwing", "sdk::guarded", "value")}, "Clang binding signature validation failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan.Functions = tc.plan
			out, err := Discover(ctx, plan, options)
			if len(out) != 0 || err == nil || (tc.want != "" && !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("expected rejection containing %q: %q (%v)", tc.want, out, err)
			}
		})
	}
}
