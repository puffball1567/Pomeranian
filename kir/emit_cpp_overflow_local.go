package kir

import (
	"fmt"
	"strings"
)

// Signed saturation needs the signs of the original operands. Leave that
// selection in the shared template used by generic and nested expressions.
func cppDirectOverflow(e Expression) bool {
	if cppOverflowOperator(e.Op) == "" {
		return false
	}
	t := e.Arguments[0].Type
	_, signed := integerTypeWidth(t)
	return isRuntimeInteger(t) && (e.Type != t || !signed)
}

// Keep the native output object and the overflow bit separate until the
// record is constructed. This also lets the compiler schedule the final
// narrowing or saturation independently of a subsequent delete.
func cppOverflowLocal(out *strings.Builder, padding, name string, e Expression, reads map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	t := e.Arguments[0].Type
	typ := cppType(t)
	left, right := name+"_left", name+"_right"
	operands := [2]string{left, right}
	for i, arg := range e.Arguments {
		value, err := emitCPPExpressionWithEffects(arg, reads, functions, effects)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(out, "%sconst %s %s = %s;\n", padding, typ, operands[i], cppIntegerArgument(t, value))
	}
	value := name + "_value"
	fmt.Fprintf(out, "%s%s %s{};\n", padding, typ, value)
	_, builtin, _ := strings.Cut(e.Op, "-")
	check := fmt.Sprintf("__builtin_%s_overflow(%s, %s, &%s)", builtin, left, right, value)
	if e.Type != t {
		return "{" + check + ", " + value + "}", nil
	}
	bound := "kir_integer_max<" + typ + ">"
	if builtin == "sub" {
		bound = typ + "{}"
	}
	fmt.Fprintf(out, "%sif (%s) %s = %s;\n", padding, check, value, bound)
	return value, nil
}
