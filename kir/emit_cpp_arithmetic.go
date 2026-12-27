package kir

// KIR uses unsigned intermediates for fixed-width arithmetic, then restores
// the result type. This preserves values in the defined range of C++ and
// gives a defined representation at the integer boundaries.
func cppWrappingBinary(typ Type, op, left, right string) string {
	t := cppType(typ)
	work := "kir_work_t<" + t + ">"
	return "static_cast<" + t + ">(" + work + "(" + left + ") " + op + " " + work + "(" + right + "))"
}

func cppIntegerNegation(typ Type, operand string) string {
	if isRuntimeInteger(typ) {
		return cppWrappingBinary(typ, "-", "0", operand)
	}
	return "kir_neg<" + cppType(typ) + ">(" + operand + ")"
}
