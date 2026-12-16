package kir

import (
	"fmt"
	"strings"
)

// foreignStatefulFunctions computes a conservative call-graph fixed point.
// Order and recursion cannot hide a stateful operation behind a local helper.
// This is compiler analysis, not a runtime effect tracker or a purity proof.
func foreignStatefulFunctions(functions map[string]Function) map[string]bool {
	effects := map[string]bool{}
	for name, f := range functions {
		if f.hasCPPAliasParameters() || containsTrap(f.Body) || f.ForeignCPP != nil && (f.ForeignCPP.Effects == "stateful" || foreignCStringMayTrap(f.ForeignCPP) || f.ForeignCPP.ResultPassing == "array-span-copy" || foreignPointerResultMayTrap(f)) {
			effects[name] = true
		}
	}
	for {
		changed := false
		for name, f := range functions {
			if effects[name] {
				continue
			}
			walkStatementExpressions(f.Body, func(e Expression) {
				if immediateForeignEffect(e, effects) {
					effects[name] = true
					changed = true
				}
			})
		}
		if !changed {
			return effects
		}
	}
}

func walkStatementExpressions(body []Statement, visit func(Expression)) {
	for _, s := range body {
		walkStatementInputs(s, visit)
		for _, nested := range statementBodies(s) {
			walkStatementExpressions(nested, visit)
		}
	}
}

// Inputs are evaluated before a statement publishes any new local value.
func walkStatementInputs(s Statement, visit func(Expression)) {
	var expression func(Expression)
	expression = func(e Expression) {
		visit(e)
		for _, a := range e.Arguments {
			expression(a)
		}
	}
	visitStatementOperands(s, expression)
}

// Visit each expression root once. Callers decide how to traverse its operands.
func visitStatementOperands(s Statement, expression func(Expression)) {
	if s.Value != nil {
		expression(*s.Value)
	}
	if s.Condition != nil {
		expression(*s.Condition)
	}
	for _, index := range statementIndices(s) {
		expression(index)
	}
	for _, c := range s.Cases {
		for _, value := range c.Values {
			expression(value)
		}
	}
}

func immediateForeignEffect(e Expression, effects map[string]bool) bool {
	if ownedArrayMutation(e.Op) || strings.HasPrefix(e.Op, "channel-") || strings.HasPrefix(e.Op, "task-") || strings.HasPrefix(e.Op, "bounded-") || strings.HasPrefix(e.Op, "shared-") || strings.HasPrefix(e.Op, "weak-") {
		return true
	}
	return consoleOperation(e.Op) || atomicAccess(e.Op) || mmioOperation(e.Op) || e.Op == "runtime-assert" ||
		ownedArrayCallback(e.Op) || isArrayAlgorithm(e.Op) || borrowedArrayAlgorithm(e.Op) || mapPredicateOperation(e.Op) ||
		e.Op == "optional-call" || e.Op == "indirect-call" || e.Op == "call" && effects[e.Target]
}

func expressionHasForeignEffects(e Expression, effects map[string]bool) bool {
	if immediateForeignEffect(e, effects) {
		return true
	}
	for _, a := range e.Arguments {
		if expressionHasForeignEffects(a, effects) {
			return true
		}
	}
	return false
}

func needsCPPSequencing(e Expression, effects map[string]bool) bool {
	if nativeStructOperation(e.Op) || e.Op == "native-union-write" {
		// Braced initialization is ordered, and C++ assignment evaluates its
		// right-hand side before the member lvalue rooted in a local binding.
		return false
	}
	if mmioOperation(e.Op) {
		return false // The address is static and there is at most one runtime operand.
	}
	if atomicAccess(e.Op) {
		return false // Atomic lowering stages value operands and retains the storage lvalue.
	}
	if e.Op == "console-write-values" {
		return false // The write stages all values before touching the stream.
	}
	if nativeEnumFlags(e.Op) || e.Op == "bit-transform" || e.Op == "float-neighbor" {
		return false
	}
	if integerAlignmentMode(e.Op) >= 0 {
		return false
	}
	if integerNumberTheoryMode(e.Op) >= 0 {
		return false
	}
	if integerSafeMode(e.Op) >= 0 {
		return false
	}
	if cppOverflowOperator(e.Op) != "" {
		// The overflow helper takes a single ordered braced initializer.
		return false
	}
	// Writes have a checked stable receiver and evaluate their scalar RHS
	// before mutation. Other bounded primitives have one argument. Never stage
	// or copy a move-only receiver to sequence the primitive itself.
	if e.Op == "owned-write" || strings.HasPrefix(e.Op, "bounded-") {
		return false
	}
	if strings.HasPrefix(e.Op, "dynamic-") || strings.HasPrefix(e.Op, "map-") {
		return false
	}
	// Algorithms stage the input, callable environment and seed themselves.
	// Their appended environment arguments are evaluated before the seed,
	// rather than in the IR storage order.
	if isArrayAlgorithm(e.Op) || borrowedArrayAlgorithm(e.Op) {
		return false
	}
	// String and array transforms stage operands in source order, retaining an
	// owning snapshot when later evaluation could invalidate a borrowed value.
	if cppStringStagesOperands(e.Op) || cppArrayReadStagesOperands(e.Op) {
		return false
	}
	if e.Op == "array-splice" || arrayRangeEditOperation(e.Op) {
		return false
	}
	// Array construction uses ordered braced initialization; indexing uses
	// its own address-preserving staging rather than copying the array operand.
	if e.Op == "array-new" || e.Op == "array-index" || e.Op == "record-new" || e.Op == "record-merge" || e.Op == "tuple-concat" || tupleTransformOperation(e.Op) || e.Op == "optional-call" || e.Op == "indirect-call" || e.Op == "select" || e.Op == "function-coalesce" {
		return false
	}
	if len(e.Arguments) < 2 {
		return false
	}
	// Native logical operators already sequence and conditionally evaluate RHS.
	if e.Op == "binary" && (e.Operator == "&&" || e.Operator == "||") {
		return false
	}
	for _, a := range e.Arguments {
		if expressionHasForeignEffects(a, effects) {
			return true
		}
	}
	return false
}

func scalarSequenceArgument(e Expression) bool {
	return checkedSequenceArgument(e, false, false)
}

func cppValueSequenceArgument(e Expression) bool {
	return checkedSequenceArgument(e, true, false)
}

func checkedSequenceArgument(e Expression, nativeCall, genericValues bool) bool {
	if (ownedArrayExpression(e) || borrowedArrayAlgorithm(e.Op)) && !isMoveOnly(e.Type) {
		return true
	}
	if isMoveOnly(e.Type) {
		return false
	}
	_, parameter := parameterTypeName(e.Type)
	if !(genericValues && parameter) && !(nativeCall && isNativeStruct(e.Type)) && e.Type != TypeString && !isNativeEnum(e.Type) && !isRuntimeType(e.Type) && !isComplex(e.Type) && !isTaggedUnion(e.Type) && !synchronizedCapability(e.Type) && !isSharedHandle(e.Type) && !isTask(e.Type) && !isScalarRef(e.Type) && !isDynamicArray(e.Type) && !isMap(e.Type) && !isArray(e.Type) && !isRecord(e.Type) && !isFunctionValue(e.Type) && e.Type != TypeConstInt && e.Type != TypeConstBool {
		return false
	}
	for _, typ := range e.TypeArguments {
		if isMoveOnly(typ) {
			return false
		}
		_, parameter := parameterTypeName(typ)
		if !(genericValues && parameter) && typ != TypeString && !isNativeEnum(typ) && !isRuntimeType(typ) && !isComplex(typ) && !isDynamicArray(typ) && !isMap(typ) && !isArray(typ) && !isRecord(typ) && !isFunctionValue(typ) {
			return false
		}
	}
	for index, a := range e.Arguments {
		if nativeCall && (e.Op == "call" && ownerCallRValue(a) || scalarBoxSnapshotOperand(e)) {
			continue
		}
		if nativeCall && readOnlyOwnerProjectionArgument(e, index, a) {
			continue
		}
		// A native union projection stages the scalar read and leaves its
		// local storage in place. Whole unions are not sequence operands.
		if nativeCall && e.Op == "native-union-read" && a.Op == "variable" && isNativeUnion(a.Type) {
			continue
		}
		// A checked observation yields an independent scalar/record snapshot.
		// Stage that value, never its temporary owner, so later operands cannot
		// inherit an unspecified native argument order or a dangling borrow.
		if nativeCall && (e.Op == "bounded-has" || e.Op == "bounded-read") && isBoundedBox(a.Type) && ownerSelectionBranch(a) {
			continue
		}
		// Staging this scalar call result does not copy its native receiver.
		// The checked call emitter retains the callee's borrow/consume mode.
		// A native owner used as the staged operand itself remains forbidden.
		if nativeCall && a.Op == "variable" && (e.Op == "call" && stableOwnerArgumentType(a.Type) || e.Op == "owned-read" && isOwnedScalar(a.Type) || boundedBoxScalarArgument(e) && isBoundedBox(a.Type)) {
			continue
		}
		if !checkedSequenceArgument(a, nativeCall, genericValues) {
			return false
		}
	}
	return true
}

func validateFunctionForeignSequencing(f Function, effects map[string]bool, functions map[string]Function) error {
	if len(effects) == 0 {
		return nil
	}
	var failure error
	walkStatementExpressions(f.Body, func(e Expression) {
		if failure != nil || !needsCPPSequencing(e, effects) {
			return
		}
		if e.SnapshotArguments && snapshotOwnerCall(e, functions) || cppStableOwnerCallArguments(e, functions) {
			return
		}
		for _, a := range e.Arguments {
			if !cppValueSequenceArgument(a) {
				failure = fmt.Errorf("KIR function %s: stateful sibling evaluation requires scalar argument trees; ownership/generic sequencing is not connected", f.Name)
				return
			}
		}
	})
	return failure
}
