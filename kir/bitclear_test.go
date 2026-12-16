package kir

import (
	"strings"
	"testing"
)

func TestBitClearRejectsInvalidOperandTypes(t *testing.T) {
	for _, tc := range []struct{ result, left, right Type }{
		{TypeBool, TypeBool, TypeBool}, {TypeU8, TypeU8, TypeU16},
		{TypeI32, TypeBool, TypeI32}, {TypeI64, TypeI64, TypeU64},
	} {
		expression := Expression{Op: "binary", Type: tc.result, Operator: "&^",
			Arguments: []Expression{ownedVar("a", tc.left), ownedVar("b", tc.right)}}
		module := Module{Version: Version, Name: "bitclear", Entry: "entry", Functions: []Function{
			{Name: "Clear", Symbol: "clear", Result: tc.result,
				Parameters: []Value{{Name: "a", Type: tc.left}, {Name: "b", Type: tc.right}}, Body: []Statement{ownedReturn(expression)}},
			{Name: "Result", Symbol: "entry", ExportC: true, Result: TypeU32,
				Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeU32, Value: "0"})}},
		}}
		if err := Validate(module); err == nil || !strings.Contains(err.Error(), "binary &^ is invalid") {
			t.Fatalf("%+v: %v", tc, err)
		}
		if _, err := EmitGo(module, "generated"); err == nil {
			t.Fatal("Go accepted malformed bit clear")
		}
		if _, err := EmitCPP(module); err == nil {
			t.Fatal("C++ accepted malformed bit clear")
		}
	}
}

// Compile-time evaluation must also avoid UB. This independently pins the
// promotion regression that 16-bit runtime multiplication exposed under UBSan.
func TestCPPIntegerHelpersRemainUnsignedDuringPromotion(t *testing.T) {
	source := "// @koichiro file\n// @spatial file\n// @initcheck file\n" + cppPrelude + `
static_assert(std::is_unsigned_v<kir_work_t<std::uint16_t>>);
static_assert(kir_mul<std::uint16_t>(65535, 65535) == 1);
static_assert(kir_mul<std::int16_t>(-1, -1) == 1);
static_assert(kir_add<std::uint16_t>(65535, 1) == 0);
static_assert(kir_sub<std::uint16_t>(0, 1) == 65535);
static_assert(kir_neg<std::int16_t>(-32768) == -32768);
static_assert(kir_mul<std::uint64_t>(UINT64_MAX, UINT64_MAX) == 1);
int main() { return 0; }
`
	checkCPPScalarSource(t, source)
	runStandaloneCPP(t, []byte(source), nil)
}
