package kir

import "strings"

// Scalar elements can initialize the vector directly. Calls and move-only
// elements retain their individual evaluation and destruction scopes.
func cppScalarVectorLiteral(e Expression) bool {
	if e.Op != "dynamic-new" {
		return false
	}
	element, ok := DynamicArrayInfo(e.Type)
	return ok && nativeAggregateScalar(element) && cppReadOnlyOperand(e)
}

// List initialization sequences the elements left to right. Convert each
// element explicitly because C++ promotes narrow operands in arithmetic.
func cppVectorList(typ Type, args []string) string {
	element, _ := DynamicArrayInfo(typ)
	items := make([]string, len(args))
	for i, arg := range args {
		items[i] = "static_cast<" + cppType(element) + ">(" + arg + ")"
	}
	return cppType(typ) + "{" + strings.Join(items, ", ") + "}"
}

func cppVectorLocal(e Expression, reads map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	args := make([]string, len(e.Arguments))
	for i, arg := range e.Arguments {
		value, err := emitCPPExpressionWithEffects(arg, reads, functions, effects)
		if err != nil {
			return "", err
		}
		args[i] = value
	}
	return cppVectorList(e.Type, args), nil
}
