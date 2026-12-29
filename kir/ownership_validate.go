package kir

import (
	"fmt"
	"slices"
)

type ownershipFlow struct {
	function   Function
	types      map[string]Type
	modes      map[string]OwnershipMode
	moved      map[string]bool
	readOnly   map[string]bool
	references map[string]referenceOrigins
	breaks     *[]map[string]bool
	continues  *[]map[string]bool
	terminated bool
}

func validateOwnershipFlow(function Function, functions map[string]Function) error {
	flow := ownershipFlow{
		function:   function,
		types:      make(map[string]Type, len(function.Parameters)),
		modes:      make(map[string]OwnershipMode, len(function.Parameters)),
		moved:      map[string]bool{},
		readOnly:   map[string]bool{},
		references: map[string]referenceOrigins{},
	}
	for _, parameter := range function.Parameters {
		flow.types[parameter.Name] = parameter.Type
		if parameter.cppConstAlias() {
			flow.readOnly[parameter.Name] = true
		}
		flow.modes[parameter.Name] = parameter.Ownership
		if slices.Contains(function.KoichiroFrees, parameter.Name) {
			// The callee owns the parameter, while the body borrows it from
			// its release guard. Neither a move nor a rebind can bypass cleanup.
			flow.modes[parameter.Name] = OwnershipBorrowMut
		}
		if isScalarRef(parameter.Type) {
			flow.references[parameter.Name] = referenceOrigins{"@ref:" + parameter.Name}
		}
	}
	return validateOwnershipStatements(function, function.Body, &flow, functions)
}

func validateOwnershipStatements(function Function, statements []Statement, flow *ownershipFlow, functions map[string]Function) error {
	for index, statement := range statements {
		context := fmt.Sprintf("KIR function %s statement %d", function.Name, index)
		switch statement.Op {
		case "throw":
			if err := validateOwnershipValue(*statement.Value, flow, functions); err != nil {
				return fmt.Errorf("%s: %w", context, err)
			}
			flow.terminated = true
			return nil
		case "try":
			inner, handler := copyOwnershipFlow(*flow), copyOwnershipFlow(*flow)
			if err := validateOwnershipStatements(function, statement.Body, &inner, functions); err != nil {
				return err
			}
			handler.types[statement.Name] = TypeI64
			handler.modes[statement.Name] = OwnershipValue
			if err := validateOwnershipStatements(function, statement.Else, &handler, functions); err != nil {
				return err
			}
			// Type validation forbids exceptional joins that change outer owners.
			if !StatementFallsThrough(statement) {
				flow.terminated = true
				return nil
			}
		case "array-set", "array-update", "record-set", "value-set", "value-update":
			if flow.readOnly[statement.Name] {
				return fmt.Errorf("%s cannot write read-only local %s", context, statement.Name)
			}
			if ownedRecordWriteStatement(statement) {
				if err := validateOwnedRecordWrite(statement, flow, functions); err != nil {
					return fmt.Errorf("%s: %w", context, err)
				}
			}
			for _, e := range statementIndices(statement) {
				if err := validateOwnershipValue(e, flow, functions); err != nil {
					return fmt.Errorf("%s: %w", context, err)
				}
			}
			if err := validateOwnershipValue(*statement.Value, flow, functions); err != nil {
				return fmt.Errorf("%s: %w", context, err)
			}
		case "switch":
			if err := validateSwitchOwnershipFlow(function, statement, flow, functions); err != nil {
				return err
			}
			if flow.terminated {
				return nil
			}
		case "break", "continue":
			if statement.Op == "break" && flow.breaks != nil {
				*flow.breaks = append(*flow.breaks, copyMovedState(*flow))
			}
			if statement.Op == "continue" && flow.continues != nil {
				*flow.continues = append(*flow.continues, copyMovedState(*flow))
			}
			flow.terminated = true
			return nil
		case "while", "for":
			if err := validateLoopOwnershipFlow(function, statement, flow, functions); err != nil {
				return fmt.Errorf("%s: %w", context, err)
			}
		case "discard", "defer":
			if err := validateOwnershipValue(*statement.Value, flow, functions); err != nil {
				return fmt.Errorf("%s: %w", context, err)
			}
		case "block":
			inner := copyOwnershipFlow(*flow)
			if err := validateOwnershipStatements(function, statement.Body, &inner, functions); err != nil {
				return err
			}
			for name := range flow.types {
				flow.moved[name] = inner.moved[name]
			}
			if inner.terminated {
				flow.terminated = true
				return nil
			}
		case "declare":
			if statement.CPPAlias != "" && statement.CPPAlias != cppScalarNew && cppLocalTemporaryRoot(statement) == nil {
				root, ok := cppAliasRoot(*statement.Value)
				if !ok {
					return fmt.Errorf("%s: native alias requires live storage", context)
				}
				if !statement.ReadOnly && (flow.readOnly[root] || flow.modes[root] == OwnershipBorrow || flow.modes[root] == OwnershipBorrowMut) {
					return fmt.Errorf("%s: mutable C++ alias requires writable storage %s", context, root)
				}
			}
			if statement.Value != nil {
				if err := validateOwnershipValue(*statement.Value, flow, functions); err != nil {
					return fmt.Errorf("%s: %w", context, err)
				}
			}
			flow.types[statement.Name] = statement.Type
			flow.modes[statement.Name] = OwnershipValue
			flow.moved[statement.Name] = false
			flow.readOnly[statement.Name] = statement.ReadOnly
			if isScalarRef(statement.Type) {
				root, err := scalarReferenceRoots(*statement.Value, flow)
				if err != nil {
					return fmt.Errorf("%s: %w", context, err)
				}
				flow.references[statement.Name] = root
			}
		case "assign":
			if isMoveOnly(statement.Type) {
				if err := validateOwnerNotObserved(statement.Name, flow); err != nil {
					return fmt.Errorf("%s: %w", context, err)
				}
			}
			if flow.readOnly[statement.Name] {
				return fmt.Errorf("%s cannot rebind read-only local %s", context, statement.Name)
			}
			if isMoveOnly(statement.Type) && expressionUsesName(*statement.Value, statement.Name) && !ownedArrayFactory(*statement.Value) && !nativeOwnerCallReplacement(*statement.Value, functions) {
				return fmt.Errorf("%s cannot replace owner %s using itself", context, statement.Name)
			}
			if err := validateOwnershipValue(*statement.Value, flow, functions); err != nil {
				return fmt.Errorf("%s: %w", context, err)
			}
			if flow.modes[statement.Name] == OwnershipBorrow || flow.modes[statement.Name] == OwnershipBorrowMut {
				return fmt.Errorf("%s cannot rebind borrowed parameter %s", context, statement.Name)
			}
			flow.moved[statement.Name] = false
		case "if":
			if err := validateOwnershipValue(*statement.Condition, flow, functions); err != nil {
				return fmt.Errorf("%s condition: %w", context, err)
			}
			thenFlow := copyOwnershipFlow(*flow)
			elseFlow := copyOwnershipFlow(*flow)
			if err := validateOwnershipStatements(function, statement.Then, &thenFlow, functions); err != nil {
				return err
			}
			if err := validateOwnershipStatements(function, statement.Else, &elseFlow, functions); err != nil {
				return err
			}
			for name := range flow.types {
				// Only paths reaching the join contribute a moved state.
				switch {
				case thenFlow.terminated:
					flow.moved[name] = elseFlow.moved[name]
				case elseFlow.terminated:
					flow.moved[name] = thenFlow.moved[name]
				default:
					flow.moved[name] = thenFlow.moved[name] || elseFlow.moved[name]
				}
			}
			if thenFlow.terminated && elseFlow.terminated {
				flow.terminated = true
				return nil
			}
		case "trap":
			flow.terminated = true
			return nil
		case "return":
			if statement.Value != nil {
				if err := validateOwnershipValue(*statement.Value, flow, functions); err != nil {
					return fmt.Errorf("%s: %w", context, err)
				}
			}
			flow.terminated = true
			return nil
		}
	}
	return nil
}

func validateOwnershipExpression(expression Expression, flow *ownershipFlow, functions map[string]Function) error {
	if borrowedArrayAlgorithm(expression.Op) {
		return validateBorrowedArrayOwnership(expression, flow, functions)
	}
	if ownedArrayExpression(expression) {
		return validateOwnedArrayExpression(expression, flow, functions)
	}
	if stagedArrayAlgorithm(flow.function, expression) {
		for _, i := range arrayCallbackOrder(expression) {
			if err := validateOwnershipExpression(expression.Arguments[i], flow, functions); err != nil {
				return err
			}
		}
		return nil
	}
	if lazyOwnershipExpression(expression) {
		return validateLazyOwnershipExpression(expression, flow, functions)
	}
	if expression.Op == "owned-write" || expression.Op == "bounded-write" {
		// The scalar RHS finishes before payload replacement. The receiver
		// is a stable binding/field, so acquiring it has no evaluation side effect.
		if err := validateOwnershipExpression(expression.Arguments[1], flow, functions); err != nil {
			return err
		}
		owner := expression.Arguments[0]
		if err := validateOwnershipExpression(owner, flow, functions); err != nil {
			return err
		}
		root, _ := mutableOwnerRoot(owner)
		return validateMutableBorrow(root.Name, flow)
	}
	if expression.Op == "record-new" || expression.Op == "record-merge" {
		for _, argument := range expression.Arguments {
			if err := validateOwnershipExpression(argument, flow, functions); err != nil {
				return err
			}
			if isMoveOnly(argument.Type) && argument.Op == "variable" {
				if flow.modes[argument.Name] == OwnershipBorrow || flow.modes[argument.Name] == OwnershipBorrowMut {
					if expression.Op == "record-merge" {
						return fmt.Errorf("borrowed value %s cannot be spread as a whole owner", argument.Name)
					}
					return fmt.Errorf("borrowed value %s cannot be stored in an owning record", argument.Name)
				}
				flow.moved[argument.Name] = true
			}
		}
		return nil
	}
	if expression.Op == "variable" {
		if flow.moved[expression.Name] {
			return fmt.Errorf("ownership value %s is used after consume", expression.Name)
		}
		return nil
	}
	if expression.Op == "intrinsic" && expression.Intrinsic == CPPMoveIntrinsic {
		argument := expression.Arguments[0]
		if err := validateOwnershipExpression(argument, flow, functions); err != nil {
			return err
		}
		if isOwnershipBearing(argument.Type) {
			if argument.Op != "variable" {
				return fmt.Errorf("ownership consume requires a variable or temporary")
			}
			if flow.modes[argument.Name] == OwnershipBorrow || flow.modes[argument.Name] == OwnershipBorrowMut {
				return fmt.Errorf("borrowed value %s cannot be consumed", argument.Name)
			}
			flow.moved[argument.Name] = true
		}
		return nil
	}
	if expression.Op == "call" {
		if expression.SnapshotArguments && snapshotOwnerCall(expression, functions) {
			return validateSnapshotOwnerCall(expression, flow, functions)
		}
		callee := functions[expression.Target]
		for _, a := range expression.Arguments {
			if nativeOwnerRValue(a) && !cppStableOwnerCallArguments(expression, functions) {
				return fmt.Errorf("native temporary arguments require a concrete staged call signature")
			}
		}
		substitutions := make(map[string]Type, len(expression.TypeArguments))
		for index, typ := range expression.TypeArguments {
			substitutions[callee.TypeParameters[index].Name] = typ
		}
		aliases := map[string]OwnershipMode{}
		for index, argument := range expression.Arguments {
			if err := validateOwnershipExpression(argument, flow, functions); err != nil {
				return err
			}
			if p := callee.Parameters[index]; p.CPPAlias != "" && !p.cppConstAlias() && p.cppArgumentTemporaryRoot(&argument) == nil {
				if root, ok := cppAliasRoot(argument); !ok || flow.readOnly[root] {
					return fmt.Errorf("mutable native alias parameter %s requires writable storage", p.Name)
				}
			}
			if callee.writableCBuffer(index) && (flow.readOnly[argument.Name] || flow.modes[argument.Name] != OwnershipValue) {
				return fmt.Errorf("writable C buffer requires mutable array storage %s", argument.Name)
			}
			mode := callee.Parameters[index].Ownership
			parameterType := substituteType(callee.Parameters[index].Type, substitutions)
			if mode == OwnershipConsume && !isOwnershipBearing(parameterType) {
				mode = OwnershipValue
			}
			if mode == OwnershipBorrowMut {
				root, stable := mutableOwnerRoot(argument)
				// Ordinary generic mutable-reference parameters also accept stable
				// scalar/value locals; owning projections retain their root rules.
				if argument.Op == "variable" && !stable {
					if !scalarLoopValueType(flow.function, argument.Type) {
						return fmt.Errorf("mutable borrow parameter %s requires provably independent value storage", callee.Parameters[index].Name)
					}
					root, stable = argument, true
				}
				if !stable && !((ownerCallRValue(argument) || temporaryOwnerFieldArgument(argument)) && cppStableOwnerCallArguments(expression, functions)) {
					return fmt.Errorf("mutable borrow parameter %s requires a variable or stable owning-record field", callee.Parameters[index].Name)
				}
				if stable {
					if err := validateMutableBorrow(root.Name, flow); err != nil {
						return err
					}
				}
			}
			if argument.Op == "variable" && (mode == OwnershipBorrow || mode == OwnershipBorrowMut || mode == OwnershipConsume) {
				if previous, exists := aliases[argument.Name]; exists && (previous == OwnershipBorrowMut || mode == OwnershipBorrowMut || previous == OwnershipConsume || mode == OwnershipConsume) {
					return fmt.Errorf("ownership alias %s is incompatible within one call", argument.Name)
				}
				aliases[argument.Name] = mode
			}
			if mode == OwnershipConsume && isOwnershipBearing(parameterType) && argument.Op == "variable" {
				if flow.modes[argument.Name] == OwnershipBorrow || flow.modes[argument.Name] == OwnershipBorrowMut {
					return fmt.Errorf("borrowed value %s cannot be passed to consuming parameter", argument.Name)
				}
				flow.moved[argument.Name] = true
			}
		}
		return nil
	}
	for _, argument := range expression.Arguments {
		if err := validateOwnershipExpression(argument, flow, functions); err != nil {
			return err
		}
	}
	return nil
}

func copyOwnershipFlow(source ownershipFlow) ownershipFlow {
	result := ownershipFlow{
		function: source.function,
		types:    make(map[string]Type, len(source.types)), modes: make(map[string]OwnershipMode, len(source.modes)),
		moved:      make(map[string]bool, len(source.moved)),
		readOnly:   make(map[string]bool, len(source.readOnly)),
		references: make(map[string]referenceOrigins, len(source.references)),
		breaks:     source.breaks,
		continues:  source.continues,
		terminated: source.terminated,
	}
	for name, typ := range source.types {
		result.types[name] = typ
	}
	for name, mode := range source.modes {
		result.modes[name] = mode
	}
	for name, moved := range source.moved {
		result.moved[name] = moved
	}
	for name, readOnly := range source.readOnly {
		result.readOnly[name] = readOnly
	}
	for name, root := range source.references {
		result.references[name] = root
	}
	return result
}
