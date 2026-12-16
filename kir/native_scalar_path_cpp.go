package kir

func (step nativeStructPathStep) indexHelper(dimension int) string {
	if step.valueArray {
		return "kir_array_at"
	}
	if dimension == 0 && step.field != "" {
		return cppArrayFieldHelperName(step.field, step.dimensions[dimension])
	}
	return cppNativeArrayIndexHelperName(step.dimensions[dimension])
}

func simpleNativeIndices(path []nativeStructPathStep) bool {
	for _, step := range path {
		if !simpleArrayIndices(step.indices) {
			return false
		}
	}
	return true
}

// A scalar read takes a value from checked storage. Built-in assignment
// selects its target once, after evaluating the RHS. Preserve the arithmetic
// helpers for operations affected by overflow, division or shift counts.
func directNativeScalarAccess(e, right Expression, updateType Type) bool {
	if !nativeStructWrite(e.Op) {
		return isRuntimeType(e.Type)
	}
	if right.Op != "variable" && right.Op != "constant" {
		return false
	}
	switch e.Operator {
	case "":
		return isRuntimeType(right.Type)
	case "&", "|", "^":
		return isRuntimeInteger(updateType) && right.Type == updateType
	}
	return false
}
