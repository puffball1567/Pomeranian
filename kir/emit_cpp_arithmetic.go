package kir

// Convert before the operation. In particular, two uint16_t operands can
// promote to signed int and overflow during multiplication. Restoring the
// declared width here also makes nested expressions observe the wrapped value.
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
