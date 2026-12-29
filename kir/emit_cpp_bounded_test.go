package kir

import (
	"strconv"
	"strings"
	"testing"
)

func TestCPPBoundedWidthAndValues(t *testing.T) {
	checkCPPWordMatrix(t, func(typ Type) []cppWordComparison {
		bits, signed := integerTypeWidth(typ)
		x, y := ownedVar("x", typ), ownedVar("y", typ)
		literal := func(value int) Expression {
			return Expression{Op: "constant", Type: typ, Value: strconv.Itoa(value)}
		}
		op := func(operator string, left, right Expression) Expression {
			return effectBinary(operator, typ, left, right)
		}
		masked := op("&", y, literal(bits-1))
		matrix := []cppWordComparison{
			{op("<<", x, masked), "a << (b % " + strconv.Itoa(bits) + ")"},
			{op(">>", x, literal(bits-1)), "x >> " + strconv.Itoa(bits-1)},
			{op("/", x, literal(7)), "x / 7"},
			{op("%", x, literal(7)), "x % 7"},
			{op("|", op("<<", x, literal(3)), op("&", y, literal(7))), "(a * 8) + (b % 8)"},
			{op("^", op("|", x, y), op("&", y, x)), "a ^ b"},
		}
		if signed {
			return append(matrix,
				cppWordComparison{op("/", x, literal(-3)), "x / -3"},
				cppWordComparison{op("%", x, literal(-3)), "x % -3"})
		}
		return append(matrix,
			cppWordComparison{op(">>", x, op("%", y, literal(bits))), "a >> (b % " + strconv.Itoa(bits) + ")"},
			cppWordComparison{op("/", x, op("|", y, literal(1))), "a / (b | 1)"},
			cppWordComparison{op("%", x, op("|", literal(1), y)), "a % (b | 1)"})
	})
}

func TestCPPBoundedOperators(t *testing.T) {
	num := func(n string) Expression { return Expression{Op: "constant", Type: TypeConstInt, Value: n} }
	u, s := ownedVar("y", TypeU8), ownedVar("y", TypeI8)
	for _, tc := range []struct {
		typ    Type
		op     string
		rhs    Expression
		direct bool
	}{
		{TypeU8, "<<", num("0"), true},
		{TypeI8, ">>", num("7"), true},
		{TypeI8, ">>", num("8"), true},
		{TypeU64, "<<", num("64"), true},
		{TypeI32, ">>", num("-1"), true},
		{TypeU64, ">>", num("18446744073709551615"), true},
		{TypeU16, "<<", effectBinary("&", TypeI8, num("15"), s), true},
		{TypeU16, ">>", effectBinary("&", TypeU8, u, num("16")), true},
		{TypeU32, ">>", effectBinary("%", TypeU8, u, num("32")), true},
		{TypeU32, ">>", effectBinary("%", TypeU8, u, num("33")), true},
		{TypeU32, ">>", effectBinary("%", TypeU8, u, num("0")), true},
		{TypeU32, ">>", effectBinary("%", TypeI8, s, num("32")), true},
		{TypeI64, "/", num("-1"), false},
		{TypeI8, "%", num("-1"), false},
		{TypeI8, "/", num("255"), false},
		{TypeI8, "/", num("-7"), true},
		{TypeI8, "%", num("0"), false},
		{TypeU8, "/", num("256"), false},
		{TypeU8, "%", effectBinary("|", TypeU8, u, num("256")), false},
		{TypeU8, "/", effectBinary("|", TypeU8, u, num("0")), false},
		{TypeU8, "/", effectBinary("|", TypeU8, u, num("1")), true},
		{TypeI8, "%", effectBinary("|", TypeI8, s, num("1")), false},
		{ParameterType("T"), "/", num("7"), false},
		{ParameterType("T"), "<<", num("1"), false},
	} {
		// Concrete integer shifts are always the C++ operator; only
		// division keeps a helper for divisors not known to be valid.
		e := effectBinary(tc.op, tc.typ, ownedVar("x", tc.typ), tc.rhs)
		got, err := emitCPPBinary(e, []string{"x", "rhs"})
		helper := map[string]string{"<<": "kir_shl", ">>": "kir_shr", "/": "kir_div", "%": "kir_rem"}[tc.op]
		if err != nil || strings.Contains(got, " "+tc.op+" ") != tc.direct ||
			strings.HasPrefix(got, helper+"<") == tc.direct || strings.Count(got, "rhs") != 1 {
			t.Errorf("%s %s %+v: %s (%v)", tc.typ, tc.op, tc.rhs, got, err)
		}
	}
}

func TestCPPBoundedMinLiteral(t *testing.T) {
	for _, text := range []string{"-9223372036854775808", "-0x8000_0000_0000_0000"} {
		if got := cppIntegerLiteral(text); got != "(-9223372036854775807LL - 1LL)" {
			t.Errorf("minimum signed literal %s emitted as %s", text, got)
		}
	}
}
