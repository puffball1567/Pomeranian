package kir

import (
	"strings"
	"testing"
)

func TestCAdapterProjectionSignature(t *testing.T) {
	f := Function{
		Name: "run", Symbol: "c_fixture_run", Result: TypeI32,
		Parameters: []Value{
			{Name: "bytes", Type: DynamicArrayType(TypeU8), Ownership: OwnershipValue},
			{Name: "accept", Type: FunctionType([]Type{TypeI32}, TypeI32), Ownership: OwnershipValue},
		},
		ForeignCPP: &ForeignCPP{
			Header: "fixture.hpp", Symbol: "fixture::run", ObjectOperation: CFunctionOperation,
			Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Fixture.",
			ParameterPassing: []string{CBufferParameter, CCallbackParameter},
		},
	}
	if err := validateCFunction(f); err != nil {
		t.Fatal(err)
	}
	header, err := cppFunctionHeader(f)
	if err != nil || !strings.Contains(header, "const std::vector<std::uint8_t>& p0") {
		t.Fatalf("C buffer wrapper must borrow array storage: %s (%v)", header, err)
	}
	body := cppCFunctionBody(f)
	for _, text := range []string{
		"p0.empty() ? nullptr : p0.data()",
		"p0.size()",
		"if (p1 == nullptr) kir_trap();",
	} {
		if !strings.Contains(body, text) {
			t.Fatalf("missing %q in %s", text, body)
		}
	}
	f.Parameters[0].Type = DynamicArrayType(TypeBool)
	if err := validateCFunction(f); err == nil {
		t.Fatal("vector<bool> does not provide contiguous bool storage")
	}
	f.Parameters[0].Type = pointerOptionType(DynamicArrayType(TypeU8))
	if err := validateCFunction(f); err == nil {
		t.Fatal("nullable buffer requires a fixed extent")
	}
	f.Parameters[0].Type = pointerOptionType(ArrayType(2, TypeU8))
	if err := validateCFunction(f); err != nil {
		t.Fatal(err)
	}
	body = cppCFunctionBody(f)
	for _, expected := range []string{"(p0.F0 ? p0.F1.data() : nullptr)", "(p0.F0 ? p0.F1.size() : std::size_t{0})"} {
		if !strings.Contains(body, expected) {
			t.Fatalf("nullable buffer is missing %q in %s", expected, body)
		}
	}
	f.Parameters[0].Type = ArrayType(2, TypeU8)
	f.Parameters[1].Type = FunctionType([]Type{TypeString}, TypeI32)
	if err := validateCFunction(f); err == nil {
		t.Fatal("owning strings cannot cross the scalar callback ABI")
	}
}

// A read-only C buffer argument is lent by reference, so the emitter does
// not spell out an independent copy of a dynamic array variable.
func TestCBufferArgumentIsLent(t *testing.T) {
	f := Function{Name: "sum", Result: TypeI32, Parameters: []Value{
		{Name: "bytes", Type: DynamicArrayType(TypeU8), Ownership: OwnershipValue},
		{Name: "rows", Type: ArrayType(2, ArrayType(3, TypeI32)), Ownership: OwnershipValue},
	}, ForeignCPP: &ForeignCPP{ObjectOperation: CFunctionOperation, ParameterPassing: []string{CBufferParameter, CRowBufferParameter}}}
	if !f.lentCBuffer(0) || f.lentCBuffer(1) || f.lentCBuffer(2) {
		t.Fatal("only the read-only contiguous buffer is lent by this predicate")
	}
	call := Expression{Op: "call", Target: "sum", Type: TypeI32, Arguments: []Expression{
		{Op: "variable", Name: "bytes", Type: DynamicArrayType(TypeU8)},
		{Op: "variable", Name: "rows", Type: ArrayType(2, ArrayType(3, TypeI32))},
	}}
	code, err := emitCPPExpressionWithEffects(call, nil, map[string]Function{"sum": f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(code, "std::vector<std::uint8_t>(") {
		t.Fatalf("C buffer argument was copied: %s", code)
	}
}
