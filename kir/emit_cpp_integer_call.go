package kir

import "fmt"

// Stable scalar reads have no ordering dependency. Calls and checked paths
// can require a snapshot of the left value before the right side runs.
func cppStableIntegerOperand(e Expression) bool {
	return e.Op == "constant" || cppStableValueOperand(e)
}

// The source type is significant even for literals, whose C++ spelling
// carries a wider suffix. Preserve it before template argument deduction.
func cppIntegerArgument(t Type, value string) string {
	return "static_cast<" + cppType(t) + ">(" + value + ")"
}

func cppIntegerCall(e Expression, args []string, callee string) string {
	left := e.Arguments[0]
	if len(args) == 1 {
		return callee + "(" + cppIntegerArgument(left.Type, args[0]) + ")"
	}
	right := e.Arguments[1]
	if cppStableIntegerOperand(left) && cppStableIntegerOperand(right) {
		return callee + "(" + cppIntegerArgument(left.Type, args[0]) + ", " + cppIntegerArgument(right.Type, args[1]) + ")"
	}
	return fmt.Sprintf("([&]() -> %s { const %s kir_integer_left = %s; const %s kir_integer_right = %s; return %s(kir_integer_left, kir_integer_right); }())",
		cppType(e.Type), cppType(left.Type), args[0], cppType(right.Type), args[1], callee)
}
