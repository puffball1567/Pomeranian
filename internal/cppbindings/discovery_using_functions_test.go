package cppbindings

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestNamespaceUsingFunctions(t *testing.T) {
	if _, err := exec.LookPath("clang++"); err != nil {
		t.Skip("Clang unavailable")
	}
	dir := filepath.Join("..", "cppfrontendtest", "testdata", "automatic_using_functions")
	options := DiscoveryOptions{IncludeDirs: []string{dir}}
	want := kir.NativeEnumType("api.hpp", "engine::v1::Mode", kir.TypeU16)
	for _, scope := range []string{"facade", "facade::v2", "service"} {
		t.Run(scope, func(t *testing.T) {
			catalog, err := WithAutomatic(context.Background(), nil, []AutomaticHeader{{
				Name: "api", Header: "api.hpp", Namespace: scope, TrustReason: "Reviewed C++ functions.",
			}}, []ImportRequest{{"api", "advance"}, {"api", "sum"}}, options)
			if err != nil {
				t.Fatal(err)
			}
			advance := catalog.libraries["api"]["advance"]
			if advance.Result != want || len(advance.Parameters) != 1 || advance.Parameters[0].Type != want ||
				advance.ForeignCPP.Symbol != scope+"::advance" || !advance.ForeignCPP.NoThrow {
				t.Fatalf("wrong re-exported declaration: %+v", advance)
			}
		})
	}
	data, err := Discover(context.Background(), DiscoveryPlan{Version: 1, Library: "api", Header: "api.hpp",
		Functions: []DiscoverySelection{{Name: "advance", Symbol: "service::advance", TrustReason: "Reviewed C++ function."}},
	}, options)
	if err != nil {
		t.Fatal(err)
	}
	manual, err := Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if f := manual.libraries["api"]["advance"]; f.Result != want || f.ForeignCPP.Symbol != "service::advance" {
		t.Fatalf("explicit discovery lost the public declaration: %+v", f)
	}
	data, err = Discover(context.Background(), DiscoveryPlan{Version: 1, Library: "api", Header: "api.hpp",
		Functions: []DiscoverySelection{{Name: "mixed", Symbol: "service::mixed", TrustReason: "Reviewed overload.",
			Signature: &DiscoverySignature{Parameters: []kir.Type{kir.TypeI64}, Result: kir.TypeI64}}},
	}, options)
	if err != nil || !bytes.Contains(data, []byte(`"symbol": "service::mixed"`)) {
		t.Fatalf("explicit direct overload selection was lost: %s (%v)", data, err)
	}
}

func TestNamespaceUsingOverloadRejections(t *testing.T) {
	if _, err := exec.LookPath("clang++"); err != nil {
		t.Skip("Clang unavailable")
	}
	dir := filepath.Join("..", "cppfrontendtest", "testdata", "automatic_using_functions")
	mode := kir.NativeEnumType("api.hpp", "engine::v1::Mode", kir.TypeU16)
	for _, tc := range []struct {
		symbol, want string
		signature    DiscoverySignature
	}{
		{"service::overload", "no declaration matches the selected signature", DiscoverySignature{Parameters: []kir.Type{kir.TypeU64}, Result: kir.TypeU64}},
		{"service::inspect", "signature is ambiguous", DiscoverySignature{Parameters: []kir.Type{mode}, Result: kir.TypeU16}},
		{"service::inspect", "explicit noEscape promise", DiscoverySignature{Parameters: []kir.Type{mode}, Result: kir.TypeU16, ParameterPassing: []string{"const-ref"}}},
	} {
		data, err := Discover(context.Background(), DiscoveryPlan{Version: 1, Library: "api", Header: "api.hpp",
			Functions: []DiscoverySelection{{Name: "selected", Symbol: tc.symbol, TrustReason: "Reviewed overload.", Signature: &tc.signature}},
		}, DiscoveryOptions{IncludeDirs: []string{dir}})
		if err == nil || len(data) != 0 || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s: expected %q without output: %s (%v)", tc.symbol, tc.want, data, err)
		}
	}
}
