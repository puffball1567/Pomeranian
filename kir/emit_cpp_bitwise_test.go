package kir

import (
	"strings"
	"testing"
)

func TestCPPBitwiseWidthAndValues(t *testing.T) {
	checkCPPWordExpressions(t, []cppWordCase{
		{"&", false, "a & b"},
		{"|", false, "a | b"},
		{"^", false, "a ^ b"},
		{"&^", false, "a & ~b"},
		{"~", true, "~a"},
	})
}

func TestCPPBitwiseSequencing(t *testing.T) {
	e := Expression{Op: "binary", Operator: "^", Type: TypeU32, Arguments: []Expression{
		ownedCall("first", TypeU32), ownedCall("second", TypeU32),
	}}
	functions := map[string]Function{
		"first":  {Symbol: "first", Result: TypeU32},
		"second": {Symbol: "second", Result: TypeU32},
	}
	code, err := emitCPPExpressionWithEffects(e, nil, functions, map[string]bool{"first": true, "second": true})
	if err != nil || strings.Count(code, "first()") != 1 || strings.Count(code, "second()") != 1 ||
		strings.Index(code, "first()") > strings.Index(code, "second()") || !strings.Contains(code, "(kir_arg0) ^ (kir_arg1)") {
		t.Fatalf("lost ordered single evaluation: %v\n%s", err, code)
	}
}

func TestCPPBitwiseGenericHelpers(t *testing.T) {
	typ := ParameterType("T")
	for op, want := range map[string]string{
		"&": "kir_and<T>(a, b)", "|": "kir_or<T>(a, b)",
		"^": "kir_xor<T>(a, b)", "&^": "kir_and<T>(a, kir_not<T>(b))",
	} {
		if got := cppBitwiseBinary(typ, op, "a", "b"); got != want {
			t.Errorf("%s: got %s, want %s", op, got, want)
		}
	}
}

func TestCPPBitwiseChainBoundaries(t *testing.T) {
	for _, tc := range []struct {
		typ   Type
		op    string
		casts int
	}{
		{TypeU8, "|", 1},
		{TypeU16, "^", 1},
		{TypeU32, "&", 1},
		{TypeI16, "|", 2},
		{TypeU16, "+", 2},
		{TypeU16, ">>", 2},
	} {
		x, y := ownedVar("x", tc.typ), ownedVar("y", tc.typ)
		mask := Expression{Op: "constant", Type: tc.typ, Value: "7"}
		inner := effectBinary("&", tc.typ, x, y)
		outer := effectBinary(tc.op, tc.typ, inner, mask)
		got, err := emitCPPExpression(outer, map[string]string{"x": "x", "y": "y"}, nil)
		if err != nil || strings.Count(got, "static_cast<"+cppType(tc.typ)+">") != tc.casts {
			t.Errorf("%s %s: %v %s", tc.typ, tc.op, err, got)
		}
	}
}

func TestCPPBitwiseChainSequencing(t *testing.T) {
	funcs := map[string]Function{
		"left":  {Symbol: "first", Result: TypeU16},
		"right": {Symbol: "second", Result: TypeU16},
	}
	inner := effectBinary("&", TypeU16, ownedCall("left", TypeU16), ownedCall("right", TypeU16))
	outer := effectBinary("|", TypeU16, inner, ownedVar("mask", TypeU16))
	got, err := emitCPPExpressionWithEffects(outer, map[string]string{"mask": "mask"}, funcs, map[string]bool{"left": true, "right": true})
	if err != nil || strings.Count(got, "first()") != 1 || strings.Count(got, "second()") != 1 ||
		!strings.Contains(got, "auto kir_arg0 = first(); auto kir_arg1 = second();") ||
		!strings.Contains(got, "return static_cast<std::uint16_t>((kir_arg0) & (kir_arg1))") {
		t.Fatalf("unexpected chained evaluation: %v %s", err, got)
	}
}
