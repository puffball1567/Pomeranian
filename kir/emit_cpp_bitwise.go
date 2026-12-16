package kir

// Unsigned bitwise chains only use the low bits of each intermediate.
// Keep signed results explicit to preserve sign extension at the declared
// width and avoid widening an entire chain to the type of a literal.
func cppBitwiseChain(parent, child Expression) bool {
	if parent.Op != "binary" || child.Op != "binary" || parent.Type != child.Type {
		return false
	}
	if width, signed := integerTypeWidth(parent.Type); width == 0 || signed {
		return false
	}
	for _, op := range []string{parent.Operator, child.Operator} {
		if op != "&" && op != "|" && op != "^" {
			return false
		}
	}
	return true
}

func cppBitwiseInfix(op, left, right string) string {
	return "((" + left + ") " + op + " (" + right + "))"
}

// Bitwise operators preserve each low bit across integral promotions.
// Restore the declared width before a parent expression can observe the
// promoted type, especially for ~uint8_t and nested comparisons.
func cppBitwiseNot(typ Type, value string) string {
	if isRuntimeInteger(typ) {
		return "static_cast<" + cppType(typ) + ">(~(" + value + "))"
	}
	return "kir_not<" + cppType(typ) + ">(" + value + ")"
}

func cppBitwiseBinary(typ Type, op, left, right string) string {
	if op == "&^" {
		op = "&"
		right = cppBitwiseNot(typ, right)
	}
	if isRuntimeInteger(typ) {
		return "static_cast<" + cppType(typ) + ">" + cppBitwiseInfix(op, left, right)
	}
	helper := map[string]string{"&": "kir_and", "|": "kir_or", "^": "kir_xor"}[op]
	return helper + "<" + cppType(typ) + ">(" + left + ", " + right + ")"
}
