package kir

import (
	"strings"
	"testing"
)

func TestCWritableBufferProjection(t *testing.T) {
	array := DynamicArrayType(TypeU8)
	f := Function{
		Name: "fill", Symbol: "fill", Result: TypeI32,
		Parameters: []Value{{Name: "dst", Type: array, Ownership: OwnershipValue}, {Name: "value", Type: TypeU8, Ownership: OwnershipValue}},
		ForeignCPP: &ForeignCPP{
			Header: "fixture.hpp", Symbol: "fixture::fill", ObjectOperation: CFunctionOperation,
			Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Writes only to the supplied range.",
			ParameterPassing: []string{CWritableBufferParameter, "value"},
		},
	}
	if err := validateCFunction(f); err != nil {
		t.Fatal(err)
	}
	header, err := cppFunctionHeader(f)
	if err != nil || !strings.Contains(header, "std::vector<std::uint8_t>& p0") || strings.Contains(header, "const std::vector") {
		t.Fatalf("missing mutable reference: %s (%v)", header, err)
	}
	if body := cppCFunctionBody(f); !strings.Contains(body, "(*)(std::uint8_t*, std::size_t, std::uint8_t)") {
		t.Fatal(body)
	}
	funcs := map[string]Function{"fill": f, "paint": {Name: "paint", Symbol: "paint", Result: TypeU8}}
	expr := Expression{Op: "call", Target: "fill", Type: TypeI32, Arguments: []Expression{
		{Op: "variable", Name: "dst", Type: array}, {Op: "call", Target: "paint", Type: TypeU8},
	}}
	// A stateful sibling must be evaluated before the call, with no snapshot of dst.
	for _, effects := range []map[string]bool{nil, {"paint": true}} {
		code, err := emitCPPExpressionWithEffects(expr, map[string]string{"dst": "bytes"}, funcs, effects)
		if err != nil || !strings.Contains(code, "fill(bytes, ") || strings.Count(code, "paint()") != 1 {
			t.Fatalf("lost destination identity or duplicated sibling: %s (%v)", code, err)
		}
	}
	ref := Expression{Op: "function-ref", Target: "fill", Type: FunctionType([]Type{array, TypeU8}, TypeI32)}
	if err := validateExpression(Function{}, ref, nil, funcs, nil); err == nil || !strings.Contains(err.Error(), "direct call") {
		t.Fatalf("writable buffer lost through function pointer: %v", err)
	}
	for _, typ := range []Type{DynamicArrayType(TypeBool), pointerOptionType(ArrayType(2, TypeU8)), TypeString} {
		f.Parameters[0].Type = typ
		if err := validateCFunction(f); err == nil {
			t.Fatalf("accepted %s as writable", typ)
		}
	}
	f.Parameters[0].Type = array
	f.Parameters[1].Type = array
	for _, mode := range []string{CBufferParameter, CWritableBufferParameter} {
		f.ForeignCPP.ParameterPassing[1] = mode
		if err := validateCFunction(f); err == nil {
			t.Fatalf("accepted aliasable second buffer %s", mode)
		}
	}
}

func TestCWritableRowBufferProjection(t *testing.T) {
	matrix := ArrayType(2, ArrayType(3, TypeI32))
	f := Function{
		Name: "edit", Symbol: "edit", Result: TypeI32,
		Parameters: []Value{{Name: "dst", Type: matrix, Ownership: OwnershipValue}},
		ForeignCPP: &ForeignCPP{
			Header: "fixture.hpp", Symbol: "fixture::edit", ObjectOperation: CFunctionOperation,
			Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Writes only to supplied rows.",
			ParameterPassing: []string{CWritableRowBufferParameter},
		},
	}
	if err := validateCFunction(f); err != nil {
		t.Fatal(err)
	}
	const refType = "std::array<std::array<std::int32_t, 3>, 2>&"
	header, err := cppFunctionHeader(f)
	if err != nil || !strings.Contains(header, refType+" p0") || strings.Contains(header, "const "+refType) {
		t.Fatalf("missing mutable row reference: %s (%v)", header, err)
	}
	if body := cppCFunctionBody(f); !strings.Contains(body, "(*)("+refType+")") {
		t.Fatal(body)
	}
	ref := Expression{Op: "function-ref", Target: "edit", Type: FunctionType([]Type{matrix}, TypeI32)}
	if err := validateExpression(Function{}, ref, nil, map[string]Function{"edit": f}, nil); err == nil || !strings.Contains(err.Error(), "direct call") {
		t.Fatalf("writable rows lost their storage through a function pointer: %v", err)
	}
	f.Result = TypeVoid
	if err := validateCFunction(f); err == nil {
		t.Fatal("accepted writable rows without an integer status")
	}
}
