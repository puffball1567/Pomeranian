package kir

import (
	"strings"
	"testing"
)

func TestCPPArithmeticWidthAndValues(t *testing.T) {
	checkCPPWordExpressions(t, []cppWordCase{
		{"+", false, "a + b"},
		{"-", false, "a - b"},
		{"*", false, "a * b"},
		{"-", true, "0 - a"},
	})
}

func TestCPPArithmeticSequencing(t *testing.T) {
	functions := map[string]Function{
		"left":  {Symbol: "first", Result: TypeI16},
		"right": {Symbol: "second", Result: TypeI16},
	}
	for _, op := range []string{"+", "-", "*"} {
		e := Expression{Op: "binary", Type: TypeI16, Operator: op, Arguments: []Expression{
			ownedCall("left", TypeI16), ownedCall("right", TypeI16),
		}}
		got, err := emitCPPExpressionWithEffects(e, nil, functions, map[string]bool{"left": true, "right": true})
		if err != nil || strings.Count(got, "first()") != 1 || strings.Count(got, "second()") != 1 ||
			!strings.Contains(got, "auto kir_arg0 = first(); auto kir_arg1 = second();") ||
			!strings.Contains(got, "(kir_arg0) "+op+" kir_work_t<std::int16_t>(kir_arg1)") {
			t.Errorf("unordered arithmetic: %v\n%s", err, got)
		}
	}
}

func TestCPPArithmeticHelperBoundaries(t *testing.T) {
	for _, tc := range []struct {
		typ      Type
		op, want string
	}{
		{ParameterType("T"), "+", "kir_add<T>(x, y)"},
		{ParameterType("T"), "-", "kir_sub<T>(x, y)"},
		{ParameterType("T"), "*", "kir_mul<T>(x, y)"},
		{TypeI32, "/", "kir_div<std::int32_t>(x, y)"},
		{TypeU16, "%", "kir_rem<std::uint16_t>(x, y)"},
		{TypeF64, "+", "kir_float_add<double>(x, y)"},
	} {
		e := Expression{Op: "binary", Type: tc.typ, Operator: tc.op, Arguments: []Expression{
			ownedVar("x", tc.typ), ownedVar("y", tc.typ),
		}}
		got, err := emitCPPBinary(e, []string{"x", "y"})
		if err != nil || got != tc.want {
			t.Errorf("%s %s: got %s, want %s (%v)", tc.typ, tc.op, got, tc.want, err)
		}
	}
	if got := cppIntegerNegation(ParameterType("T"), "x"); got != "kir_neg<T>(x)" {
		t.Fatalf("generic negation: %s", got)
	}
}
