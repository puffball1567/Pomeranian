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

func cppBoundedShiftCount(count Expression, width int) bool {
	if n, ok := cppUnsignedLiteral(count, 64); ok {
		return n < uint64(width)
	}
	if count.Op != "binary" || len(count.Arguments) != 2 || !isRuntimeInteger(count.Type) {
		return false
	}
	switch count.Operator {
	case "&":
		// A small mask clears the sign bit even for a signed count.
		for _, operand := range count.Arguments {
			if mask, ok := cppUnsignedLiteral(operand, 64); ok && mask < uint64(width) {
				return true
			}
		}
	case "%":
		bits, signed := integerTypeWidth(count.Type)
		n, ok := cppUnsignedLiteral(count.Arguments[1], bits)
		return !signed && ok && n != 0 && n <= uint64(width)
	}
	return false
}

func cppIntegerShift(e Expression, left, right string) string {
	t := cppType(e.Type)
	width, _ := integerTypeWidth(e.Type)
	if width != 0 && cppBoundedShiftCount(e.Arguments[1], width) {
		value := t + "(" + left + ")"
		if e.Operator == "<<" {
			value = "kir_work_t<" + t + ">(" + left + ")"
		}
		return "static_cast<" + t + ">(" + value + " " + e.Operator + " (" + right + "))"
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
