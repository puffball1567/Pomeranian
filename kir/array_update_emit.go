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
	if element == TypeString && s.Operator == "+" {
		return padding + "{\n" + staging + padding + "  " + cppStringElementAppend(target, right, *s.Value) + "\n" + padding + "}\n", nil
	}
	updated, err := emitCPPStagedUpdate(element, s.Operator, *s.Value)
	if err != nil {
		return "", err
	}
	return padding + "{\n" +
		staging +
		padding + "  auto kir_rhs = " + right + ";\n" +
		padding + "  auto& kir_current = " + target + ";\n" +
		padding + "  " + updated + ";\n" + padding + "}\n", nil
}

// Shared by indexed arrays and mixed record/array paths after validation.
func emitCPPStagedUpdate(element Type, operator string, right Expression) (string, error) {
	// The RHS is already a value snapshot, including for self-append.
	if element == TypeString && operator == "+" {
		return "kir_current += kir_rhs", nil
	}
	value, err := emitCPPUpdateOperands(element, operator, right, "kir_current", "kir_rhs")
	if err != nil {
		return "", err
	}
	return "kir_current = " + value, nil
}

func emitCPPUpdateOperands(element Type, operator string, right Expression, target, value string) (string, error) {
	operation := compoundUpdateType(element, right.Type, operator)
	left := Expression{Op: "variable", Type: operation}
	binary := Expression{Op: "binary", Type: operation, Operator: operator, Arguments: []Expression{left, right}}
	result, err := emitCPPBinary(binary, []string{cppCoerce(operation, element, target), value})
	if err != nil {
		return "", err
	}
	return cppCoerce(element, operation, result), nil
}

func emitGoCompoundUpdate(element Type, operator string, right Type, target, value string) string {
	operation := compoundUpdateType(element, right, operator)
	if operation == element {
		if operator != "<<" && operator != ">>" {
			value = goCoerce(element, right, value)
		}
		return target + " " + operator + "= " + value
	}
	left := goCoerce(operation, element, "*kir_update_target")
	result := goCoerce(element, operation, left+" "+operator+" kir_update_rhs")
	return "{ kir_update_target := &(" + target + "); kir_update_rhs := " + value + "; *kir_update_target = " + result + " }"
}
