package kir

import "slices"

// InferOwnership resolves omitted function-parameter ownership without
// changing source-visible semantics. Fixed-width scalars stay values. Generic
// and move-only values become read-only borrows unless their KIR body
// mutates, transfers ownership or rebinds the parameter. Scalar/record/native owners may
// acquire a mutable borrow; consumption takes precedence over mutation.
// Explicit modes are used by
// the checked front end for mutation and FFI contracts, not by end users.
// A NoConsume contract permits inferred mutable borrowing but never transfer;
// attempted consumption or rebinding fails ordinary body validation.
func InferOwnership(module Module) Module {
	result := module
	result.Functions = append([]Function(nil), module.Functions...)
	for index := range result.Functions {
		result.Functions[index].Parameters = append([]Value(nil), module.Functions[index].Parameters...)
	}

	for functionIndex := range result.Functions {
		function := &result.Functions[functionIndex]
		for parameterIndex := range function.Parameters {
			parameter := &function.Parameters[parameterIndex]
			if parameter.Ownership != OwnershipAuto {
				continue
			}
			parameter.Ownership = OwnershipValue
			if isOwnershipBearing(parameter.Type) {
				if !parameter.NoConsume && isOwnedScalar(parameter.Type) &&
					(slices.Contains(function.KoichiroMoves, parameter.Name) || slices.Contains(function.KoichiroFrees, parameter.Name)) {
					parameter.Ownership = OwnershipConsume
					continue
				}
				if !parameter.NoConsume && isMoveOnly(parameter.Type) && statementsAssignName(function.Body, parameter.Name) {
					parameter.Ownership = OwnershipConsume
				} else if parameter.NoConsume || !statementsAssignName(function.Body, parameter.Name) {
					parameter.Ownership = OwnershipBorrow
					if isNativeObject(parameter.Type) && function.ForeignCPP != nil && function.ForeignCPP.ObjectOperation != "" {
						parameter.Ownership = nativeArgumentOwnership(*function, parameterIndex)
					}
				}
			}
		}
	}
	// Monotone fixed point, including recursive call graphs. A recursive DFS
	// that caches a provisional false can miss consumption around a cycle.
	// The index shares the cloned parameter slices with result, so each mode
	// change is already visible to subsequent scans through the same index.
	functions := functionMap(result)
	for {
		changed := false
		for fi := range result.Functions {
			function := &result.Functions[fi]
			for pi := range function.Parameters {
				parameter := &function.Parameters[pi]
				if module.Functions[fi].Parameters[pi].Ownership != OwnershipAuto ||
					!isOwnershipBearing(parameter.Type) || parameter.Ownership == OwnershipConsume {
					continue
				}
				if !parameter.NoConsume && statementsConsumeName(function.Body, parameter.Name, functions) {
					parameter.Ownership = OwnershipConsume
					changed = true
				} else if (isOwnedArray(parameter.Type) || isOwnedScalar(parameter.Type) || isOwnedRecord(parameter.Type) || isNativeObject(parameter.Type) || isBoundedBox(parameter.Type)) && parameter.Ownership == OwnershipBorrow && statementsMutateName(function.Body, parameter.Name, functions) {
					parameter.Ownership = OwnershipBorrowMut
					changed = true
				}
			}
		}
		if !changed {
			break
		}
	}
	return result
}

func statementsAssignName(statements []Statement, name string) bool {
	for _, statement := range statements {
		if statement.Op == "assign" && statement.Name == name {
			return true
		}
		for _, nested := range statementBodies(statement) {
			if statementsAssignName(nested, name) {
				return true
			}
		}
	}
	return false
}

func statementsConsumeName(statements []Statement, name string, functions map[string]Function) bool {
	for _, statement := range statements {
		if statement.Value != nil && isMoveOnly(statement.Value.Type) && isVariableNamed(*statement.Value, name) {
			return true // Concrete owner initialization, assignment, or return.
		}
		if statement.Value != nil && expressionConsumesName(*statement.Value, name, functions) {
			return true
		}
		if statement.Condition != nil && expressionConsumesName(*statement.Condition, name, functions) {
			return true
		}
		for _, index := range statementIndices(statement) {
			if expressionConsumesName(index, name, functions) {
				return true
			}
		}
		for _, c := range statement.Cases {
			for _, value := range c.Values {
				if expressionConsumesName(value, name, functions) {
					return true
				}
			}
		}
		for _, nested := range statementBodies(statement) {
			if statementsConsumeName(nested, name, functions) {
				return true
			}
		}
	}
	return false
}

func expressionConsumesName(expression Expression, name string, functions map[string]Function) bool {
	if expression.Op == "select" && len(expression.Arguments) == 3 && ownerSelectionType(expression.Type) {
		for _, branch := range expression.Arguments[1:] {
			if isVariableNamed(branch, name) {
				return true
			}
		}
	}
	if ownedArrayExpression(expression) {
		for i, a := range expression.Arguments {
			if ownedArrayArgumentMode(expression, i) == OwnershipConsume && isVariableNamed(a, name) {
				return true
			}
		}
	}
	if expression.Op == "record-new" || expression.Op == "record-merge" {
		for _, argument := range expression.Arguments {
			if isMoveOnly(argument.Type) && isVariableNamed(argument, name) {
				return true
			}
		}
	}
	if expression.Op == "intrinsic" && expression.Intrinsic == CPPMoveIntrinsic &&
		len(expression.Arguments) == 1 && isVariableNamed(expression.Arguments[0], name) {
		return true
	}
	if expression.Op == "call" {
		if callee, ok := functions[expression.Target]; ok {
			for index, argument := range expression.Arguments {
				if index < len(callee.Parameters) && callee.Parameters[index].Ownership == OwnershipConsume && isVariableNamed(argument, name) {
					return true
				}
			}
		}
	}
	for _, argument := range expression.Arguments {
		if expressionConsumesName(argument, name, functions) {
			return true
		}
	}
	return false
}

func isVariableNamed(expression Expression, name string) bool {
	return expression.Op == "variable" && expression.Name == name
}

func isOwnershipBearing(typ Type) bool {
	_, parameter := parameterTypeName(typ)
	return parameter || isMoveOnly(typ) || isSharedHandle(typ) || isTask(typ)
}

func validOwnershipMode(mode OwnershipMode) bool {
	switch mode {
	case OwnershipValue, OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume:
		return true
	default:
		return false
	}
}
