package kir

import "strconv"

// Check the operand at its destination width. A wider nonzero literal
// may narrow to zero, or to -1 for a signed division.
func cppUnsignedLiteral(e Expression, width int) (uint64, bool) {
	if e.Op != "constant" || !isInteger(e.Type) {
		return 0, false
	}
	n, err := strconv.ParseUint(e.Value, 0, width)
	return n, err == nil
}

// A concrete integer shift is the C++ operator: each operand is promoted
// and the result converted to the KIR type. A count that is negative or not
// less than the promoted width is undefined in C++ ([expr.shift]/1); unless
// the count is a constant known to be valid, it is checked first and the
// program stops (fail-stop for an input that is undefined in C++). Narrow
// operands occur only in element or field compound updates, where the
// conversion back gives the C++ result of E1 = E1 op E2.
func cppIntegerShift(e Expression, left, right string) string {
	t := cppType(e.Type)
	if isRuntimeInteger(e.Type) && !e.GoFixedWidth {
		value := t + "(" + left + ")"
		width, _ := integerTypeWidth(e.Type)
		if width < 32 {
			value = "+" + value
			width = 32
		}
		count := "kir_shift_operand_count<" + t + ">(" + right + ")"
		if n, ok := cppUnsignedLiteral(e.Arguments[1], 64); ok && n < uint64(width) {
			count = "(" + right + ")"
		}
		return "static_cast<" + t + ">(" + value + " " + e.Operator + " " + count + ")"
	}
	helper := "kir_shl"
	if e.Operator == ">>" {
		helper = "kir_shr"
	}
	return helper + "<" + t + ">(" + left + ", " + right + ")"
}

func cppSafeDivisor(typ Type, divisor Expression) bool {
	width, signed := integerTypeWidth(typ)
	if width == 0 {
		return false
	}
	if signed {
		if divisor.Op != "constant" || !isInteger(divisor.Type) {
			return false
		}
		n, err := strconv.ParseInt(divisor.Value, 0, width)
		return err == nil && n != 0 && n != -1
	}
	if n, ok := cppUnsignedLiteral(divisor, width); ok {
		return n != 0
	}
	// An unsigned OR with a nonzero in-range literal sets at least one
	// bit that survives conversion to the operand type.
	if divisor.Op == "binary" && divisor.Operator == "|" && divisor.Type == typ {
		for _, operand := range divisor.Arguments {
			if n, ok := cppUnsignedLiteral(operand, width); ok && n != 0 {
				return true
			}
		}
	}
	return false
}

func cppIntegerDivision(e Expression, left, right string) string {
	t := cppType(e.Type)
	// The LL suffix of a literal must not change the usual arithmetic
	// conversions. Restore both operand types before dividing.
	return "static_cast<" + t + ">(" + t + "(" + left + ") " + e.Operator + " " + t + "(" + right + "))"
}
