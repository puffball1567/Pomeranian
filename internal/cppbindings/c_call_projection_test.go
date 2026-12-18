package cppbindings

import (
	"context"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCProjectionConfig(t *testing.T) {
	extent := uint64(2)
	header := CHeader{
		Name: "api", Header: "api.h", TrustReason: "Buffers and context live through this call.",
		Functions: []CFunction{{
			Name: "f", Buffers: []CBuffer{{Pointer: "data", Count: "n"}, {Pointer: "pair", Extent: &extent}},
			Callbacks: []CCallback{{Pointer: "visit", Context: "state", Lifetime: "call"}},
		}},
	}
	if err := ValidateCHeaders([]CHeader{header}); err != nil {
		t.Fatal(err)
	}
	for _, check := range []struct {
		name string
		edit func(*CHeader)
		want string
	}{
		{"no review", func(h *CHeader) { h.TrustReason = ""; h.Implementation = []string{"api.c"} }, "needs a trustReason"},
		{"count reused", func(h *CHeader) { h.Functions[0].Buffers[1].Count = "n" }, "overlapping buffer"},
		{"context used as output", func(h *CHeader) { h.Functions[0].Outputs = []string{"state"} }, "overlapping callback"},
		{"retained", func(h *CHeader) { h.Functions[0].Callbacks[0].Lifetime = "retained" }, "lifetime: call"},
	} {
		t.Run(check.name, func(t *testing.T) {
			copyHeader := header
			fn := header.Functions[0]
			fn.Buffers = append([]CBuffer(nil), fn.Buffers...)
			fn.Callbacks = append([]CCallback(nil), fn.Callbacks...)
			copyHeader.Functions = []CFunction{fn}
			check.edit(&copyHeader)
			if err := ValidateCHeaders([]CHeader{copyHeader}); err == nil || !strings.Contains(err.Error(), check.want) {
				t.Fatalf("wanted %q, got %v", check.want, err)
			}
		})
	}
}

func TestCProjectionDiscovery(t *testing.T) {
	checker := os.Getenv("KIR_KOICHIRO")
	if checker == "" {
		t.Skip("set KIR_KOICHIRO to run native contract discovery")
	}
	dir, err := filepath.Abs("../cppfrontendtest/testdata/c_projections")
	if err != nil {
		t.Fatal(err)
	}
	extent := uint64(2)
	header := CHeader{
		Name: "projections", Header: "api.h", Contracts: "api.contracts.h", TrustReason: "Reviewed fixture.",
		Functions: []CFunction{
			{Name: "sum_buffers", Buffers: []CBuffer{{Pointer: "left", Count: "left_count"}, {Pointer: "right", Count: "right_count", Extent: &extent}}},
			{Name: "apply_context", Callbacks: []CCallback{{Pointer: "transform", Context: "context", Lifetime: "call"}}},
		},
	}
	result, err := discoverC(context.Background(), header, []string{"sum_buffers", "apply_context"}, DiscoveryOptions{
		IncludeDirs: []string{dir}, Koichiro: checker,
	})
	if err != nil {
		t.Fatal(err)
	}
	sum := result.functions["sum_buffers"]
	if len(sum.Parameters) != 3 || sum.Parameters[0].Type != kir.DynamicArrayType(kir.TypeU8) ||
		sum.Parameters[1].Type != kir.TypeU32 || sum.Parameters[2].Type != kir.ArrayType(2, kir.TypeU16) {
		t.Fatalf("unexpected projected buffer parameters: %+v", sum.Parameters)
	}
	ctx := result.functions["apply_context"]
	if len(ctx.Parameters) != 2 || ctx.Parameters[0].Type != kir.TypeI32 ||
		ctx.Parameters[1].Type != kir.FunctionType([]kir.Type{kir.TypeI32}, kir.TypeI32) {
		t.Fatalf("unexpected projected callback parameters: %+v", ctx.Parameters)
	}
	for _, expected := range []string{
		"::sum_buffers(static_cast<unsigned short>(p0_count), p0, p1, p2, static_cast<unsigned int>(p2_count))",
		"::apply_context(&p1, p0, &callback_apply_context_2)",
	} {
		if !strings.Contains(result.text, expected) {
			t.Fatalf("missing C call %s\n%s", expected, result.text)
		}
	}
}
