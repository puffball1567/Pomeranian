package kir

import (
	"strings"
	"testing"
)

func TestCRecordArrayPaths(t *testing.T) {
	point := RecordType([]RecordField{{"y", TypeI32}, {"x", TypeI32}})
	tile := RecordType([]RecordField{
		{"points", ArrayType(2, point)},
		{"cells", ArrayType(2, ArrayType(3, TypeU8))},
		{"size", TypeU32},
	})
	leaves, ok := CRecordLeaves(tile)
	if !ok || len(leaves) != 11 {
		t.Fatalf("unexpected expansion: %+v", leaves)
	}
	for _, check := range []struct {
		i          int
		path, slot string
		typ        Type
	}{
		{0, "cells[0][0]", ".F0[0][0]", TypeU8},
		{3, "cells[1][0]", ".F0[1][0]", TypeU8},
		{5, "cells[1][2]", ".F0[1][2]", TypeU8},
		{6, "points[0].x", ".F1[0].F0", TypeI32},
		{9, "points[1].y", ".F1[1].F1", TypeI32},
		{10, "size", ".F2", TypeU32},
	} {
		leaf := leaves[check.i]
		if strings.Join(leaf.Path, ".") != check.path || leaf.slot != check.slot || leaf.Type != check.typ {
			t.Errorf("leaf %d: %+v, want %+v", check.i, leaf, check)
		}
	}
}

func TestCRecordArrayLimits(t *testing.T) {
	record := func(typ Type) Type { return RecordType([]RecordField{{"items", typ}}) }
	grid := ArrayType(16, ArrayType(16, TypeI32))
	if leaves, ok := CRecordLeaves(record(grid)); !ok || len(leaves) != 256 {
		t.Fatalf("exact limit: got %d leaves", len(leaves))
	}
	for _, typ := range []Type{
		grid, record(ArrayType(0, TypeU8)), record(ArrayType(2, TypeString)),
		record(ArrayType(17, ArrayType(16, TypeI32))),
		RecordType([]RecordField{{"a", grid}, {"b", record(ArrayType(1, TypeI32))}}),
	} {
		if leaves, ok := CRecordLeaves(typ); ok || leaves != nil {
			t.Errorf("accepted invalid projection %s", typ)
		}
	}
}

func TestCRecordArrayOutputProjection(t *testing.T) {
	// A status plus a record output introduces another field level between
	// the wrapper result and the array. Both sides must use the same order.
	payload := RecordType([]RecordField{{"samples", ArrayType(2, ArrayType(2, TypeI32))}})
	f := Function{
		Name: "read", Symbol: "c_fixture_read",
		Parameters: []Value{{Name: "src", Type: payload, Ownership: OwnershipValue}},
		Result:     RecordType([]RecordField{{"value", payload}, {"status", TypeI32}}),
		ForeignCPP: &ForeignCPP{
			Header: "fixture.hpp", Symbol: "fixture::read", ObjectOperation: CFunctionOperation,
			Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Fixture.",
			ParameterPassing: []string{"record"},
		},
	}
	if err := validateCFunction(f); err != nil {
		t.Fatal(err)
	}
	body := cppCFunctionBody(f)
	for _, seq := range []string{
		"p0.F0[0][0], p0.F0[0][1], p0.F0[1][0], p0.F0[1][1]",
		"&kir_result.F0, &kir_result.F1.F0[0][0], &kir_result.F1.F0[0][1], &kir_result.F1.F0[1][0], &kir_result.F1.F0[1][1]",
	} {
		if !strings.Contains(body, seq) {
			t.Fatalf("missing %q in %s", seq, body)
		}
	}
	f.Result = ArrayType(2, TypeI32)
	if err := validateCFunction(f); err == nil {
		t.Fatal("a C function cannot return a bare array")
	}
	f.Result = payload
	f.Parameters[0].Type = ArrayType(2, TypeI32)
	if err := validateCFunction(f); err == nil {
		t.Fatal("bare arrays require pointer parameter handling")
	}
}
