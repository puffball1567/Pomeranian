package kir

// Native compound operators would expose C++ signed overflow and integer
// promotion rules. Stage the operands once, then use the shared fixed-width
// arithmetic helpers on the checked element reference. The RHS precedes the
// element access, including when that access will trap.
func emitCPPArrayUpdate(s Statement, bindings map[string]string, functions map[string]Function, effects map[string]bool, padding string) (string, error) {
	staging, target, err := emitCPPArrayAddress(s, bindings, functions, effects, padding)
	if err != nil {
		return "", err
	}
	right, err := emitCPPExpressionWithEffects(*s.Value, bindings, functions, effects)
	if err != nil {
		return "", err
	}
	element := arrayWriteElement(s)
	updated, err := emitCPPUpdateValue(element, s.Operator, *s.Value)
	if err != nil {
		return "", err
	}
	return padding + "{\n" +
		staging +
		padding + "  auto kir_rhs = " + right + ";\n" +
		padding + "  auto& kir_current = " + target + ";\n" +
		padding + "  kir_current = " + updated + ";\n" + padding + "}\n", nil
}

// Shared by indexed arrays and mixed record/array paths after validation.
func emitCPPUpdateValue(element Type, operator string, right Expression) (string, error) {
	return emitCPPUpdateOperands(element, operator, right, "kir_current", "kir_rhs")
}

func emitCPPUpdateOperands(element Type, operator string, right Expression, target, value string) (string, error) {
	if element == TypeString {
		return target + " + " + value, nil
	}
	left := Expression{Op: "variable", Type: element}
	binary := Expression{Op: "binary", Type: element, Operator: operator, Arguments: []Expression{left, right}}
	return emitCPPBinary(binary, []string{target, value})
}
