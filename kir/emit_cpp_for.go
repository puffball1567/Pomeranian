package kir

import "strings"

// A source for initializer lowers to a two-statement scope. Keep the
// counter in the C++ header to expose its lifetime to the optimizer.
// Anything visible after the loop must stay in the enclosing scope.
func cppScopedForInitializer(body []Statement) bool {
	if len(body) != 2 || body[1].Op != "for" {
		return false
	}
	init := body[0]
	return init.Op == "declare" && isRuntimeInteger(init.Type) && init.Value != nil &&
		init.CPPAlias == "" && !init.KoichiroMove && len(init.KoichiroCalls) == 0
}

// Reuse the normal assignment semantics, including moves and checked arithmetic.
// The surrounding statement or for header supplies the delimiter.
func emitCPPAssignment(statement Statement, function Function, bindings map[string]string, bindingTypes map[string]Type, reads map[string]string, functions map[string]Function, foreignEffects map[string]bool) (string, error) {
	if bindingTypes[statement.Name] == TypeString && cppStringAppendAssignment(statement, function) {
		if suffix := statement.Value.Arguments[1]; suffix.Op == "string-literal" {
			return cppAppendLiteral(bindings[statement.Name], suffix), nil
		}
		value, err := emitCPPExpressionWithEffects(statement.Value.Arguments[1], reads, functions, foreignEffects)
		if err != nil {
			return "", err
		}
		return bindings[statement.Name] + ".append(" + value + ")", nil
	}
	valueBindings := cppDynamicAssignmentBindings(statement, function, reads)
	valueBindings = cppMapAssignmentBindings(statement, function, valueBindings)
	valueBindings = cppCheckedAssignmentBindings(statement, function, valueBindings)
	value, err := emitCPPExpressionWithEffects(*statement.Value, valueBindings, functions, foreignEffects)
	if err != nil {
		return "", err
	}
	if isMoveOnly(statement.Type) && statement.Value.Op == "variable" {
		value = "std::move(" + value + ")"
	}
	return bindings[statement.Name] + " = " + cppCoerce(bindingTypes[statement.Name], statement.Value.Type, value), nil
}

// A built-in unsigned unit step has the same wrapping semantics as KIR.
// Preserve the helper path for signed overflow, nonliteral steps, and
// bindings whose reads carry additional contract checks.
func cppUnsignedForStep(action Statement, binding, read string) string {
	switch action.Type {
	case TypeU8, TypeU16, TypeU32, TypeU64:
	default:
		return ""
	}
	e := action.Value
	if binding != read || e.Op != "binary" || e.Type != action.Type || (e.Operator != "+" && e.Operator != "-") {
		return ""
	}
	counter, step := e.Arguments[0], e.Arguments[1]
	if counter.Op != "variable" || counter.Name != action.Name || counter.Type != action.Type {
		return ""
	}
	if step.Op == "convert" && step.Type == action.Type {
		step = step.Arguments[0]
	}
	if step.Op != "constant" || !isInteger(step.Type) || step.Value != "1" {
		return ""
	}
	return e.Operator + e.Operator + binding
}

// Compound writes can require temporaries. Keep those in a local scope, while
// plain assignments and calls stay directly in the native iteration expression.
func emitCPPForPost(function Function, post []Statement, bindings map[string]string, bindingTypes map[string]Type, reads map[string]string, functions map[string]Function, localIndex *int, indent int, foreignEffects map[string]bool, proof cppContractProof) (string, error) {
	var parts []string
	for _, action := range post {
		var code string
		var err error
		switch {
		case action.Op == "assign" && !action.MaintainsInvariant && !action.KoichiroMove:
			code = cppUnsignedForStep(action, bindings[action.Name], reads[action.Name])
			if code == "" {
				code, err = emitCPPAssignment(action, function, bindings, bindingTypes, reads, functions, foreignEffects)
			}
		case action.Op == "discard" && !action.KoichiroGotoNoreturn:
			code, err = emitCPPStatementValue(action, *action.Value, reads, functions, foreignEffects)
			code = "(void)(" + code + ")"
		default:
			code, err = emitCPPStatements(function, []Statement{action}, bindings, bindingTypes, functions, localIndex, indent+1, foreignEffects, proof)
			code = "[&]() {\n" + code + strings.Repeat("  ", indent) + "}()"
		}
		if err != nil {
			return "", err
		}
		// Force the built-in comma operator even for overloaded native types.
		if len(post) > 1 && action.Op == "assign" {
			code = "(void)(" + code + ")"
		}
		parts = append(parts, code)
	}
	return strings.Join(parts, ", "), nil
}
