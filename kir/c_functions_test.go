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
	f.Parameters[0].Type = ArrayType(2, TypeU8)
	f.Parameters[1].Type = FunctionType([]Type{TypeString}, TypeI32)
	if err := validateCFunction(f); err == nil {
		t.Fatal("owning strings cannot cross the scalar callback ABI")
	}
}
