package cppbindings

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestClangDiscoveryInlineNamespaces(t *testing.T) {
	if _, err := exec.LookPath("clang++"); err != nil {
		t.Skip("Clang unavailable")
	}
	fixture := filepath.Join("..", "cppfrontendtest", "testdata", "automatic_inline_imports")
	options := DiscoveryOptions{IncludeDirs: []string{fixture}}
	selection := DiscoverySelection{Name: "Choose", Symbol: "vendor::choose", TrustReason: "Reviewed by-value test overloads."}
	plan := DiscoveryPlan{Version: 1, Library: "vendor", Header: "api.hpp", Functions: []DiscoverySelection{selection}}
	if out, err := Discover(context.Background(), plan, options); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "overloaded declaration") {
		t.Fatalf("expected direct and inline candidates to require a signature: %v", err)
	}

	for _, typ := range []kir.Type{kir.TypeI64, kir.TypeF64} {
		plan.Functions[0].Signature = &DiscoverySignature{Parameters: []kir.Type{typ}, Result: typ}
		out, err := Discover(context.Background(), plan, options)
		if err != nil {
			t.Fatal(err)
		}
		catalog, err := Decode(bytes.NewReader(out))
		if err != nil {
			t.Fatal(err)
		}
		entry := catalog.libraries["vendor"]["Choose"]
		if entry.Result != typ || entry.ForeignCPP == nil || entry.ForeignCPP.Symbol != "vendor::choose" {
			t.Fatalf("lost the selected type or public spelling: %+v", entry)
		}
	}
	plan.Functions[0].Symbol = "vendor::clash"
	plan.Functions[0].Signature = &DiscoverySignature{Parameters: []kir.Type{kir.TypeI64}, Result: kir.TypeI64}
	if out, err := Discover(context.Background(), plan, options); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "signature is ambiguous") {
		t.Fatalf("expected equal signatures in different namespaces to be ambiguous: %v", err)
	}
}
