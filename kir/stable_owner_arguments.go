package kir

import "strings"

// Concrete bindings and borrowed scalar Box fields use references during call
// staging. Independent temporaries use local owners. Ordinary flow checks every
// use; symbolic resource slots retain their separate lifetime restrictions.
func stableOwnerArgumentType(typ Type) bool {
	return isOwnedArray(typ) || isOwnedScalar(typ) || isOwnedRecord(typ) || isNativeObject(typ) || isBoundedBox(typ)
}

func stableOwnerFieldArgument(e Expression) bool {
	if isOwnedArray(e.Type) {
		_, ok := mutableOwnerRoot(e)
		return ok
	}
	if e.Op != "record-field" {
		return false
	}
	_, stable := scalarReferenceOwnerRoot(e)
	return stable
}

func cppStableOwnerArgument(e Expression, mode OwnershipMode) bool {
	if !stableOwnerArgumentType(e.Type) || (mode != OwnershipBorrow && mode != OwnershipBorrowMut && mode != OwnershipConsume) {
		return false
	}
	if ownerCallRValue(e) {
		return true
	}
	return e.Op == "variable" || temporaryOwnerFieldArgument(e) ||
		mode != OwnershipConsume && stableOwnerFieldArgument(e)
}

func cppStableOwnerCallArguments(e Expression, functions map[string]Function) bool {
	if e.Op != "call" {
		return false
	}
	f, ok := functions[e.Target]
	if !ok || len(f.Parameters) != len(e.Arguments) || !cppStableOwnerInstantiation(e, f) {
		return false
	}
	owner := false
	for i, a := range e.Arguments {
		if stableOwnerArgumentType(a.Type) {
			if !cppStableOwnerArgument(a, f.Parameters[i].Ownership) {
				return false
			}
			owner = true
		} else if !cppValueSequenceArgument(a) || !stableOwnerValueOperand(a) {
			return false
		}
	}
	return owner
}

func needsCPPStableOwnerCallArguments(e Expression, functions map[string]Function, effects map[string]bool) bool {
	if !cppStableOwnerCallArguments(e, functions) {
		return false
	}
	// A single temporary bound to const T& lives through the enclosing
	// full expression. A staging lambda would release its pool slot before
	// the right operand of && or ||. Mutable borrows still need an lvalue.
	if len(e.Arguments) == 1 && functions[e.Target].Parameters[0].Ownership == OwnershipBorrow &&
		ownerCallRValue(e.Arguments[0]) {
		return false
	}
	if needsCPPSequencing(e, effects) {
		return true
	}
	var ordered func(Expression) bool
	ordered = func(a Expression) bool {
		if cppOrderedOperand(a) {
			return true
		}
		for _, child := range a.Arguments {
			if ordered(child) {
				return true
			}
		}
		return false
	}
	for _, a := range e.Arguments {
		if ordered(a) {
			return true
		}
	}
	return false
}

// Scalar Box and checked bounded observations end temporary ownership at the
// staged snapshot. Raw resources keep their lifetime/copy restrictions.
func stableOwnerValueOperand(e Expression) bool {
	if ownedArrayExpression(e) && !isMoveOnly(e.Type) {
		return true
	}
	if scalarBoxSnapshotOperand(e) || stableBoundedSnapshotOperand(e) || temporaryOwnerFieldArgument(e) {
		return true
	}
	if isTask(e.Type) || strings.HasPrefix(e.Op, "task-") {
		return false
	}
	if (isMoveOnly(e.Type) || isSharedHandle(e.Type)) && e.Op != "variable" && !stableOwnerFieldArgument(e) && !temporaryOwnerFieldArgument(e) {
		return false
	}
	for _, a := range e.Arguments {
		if e.Op == "call" && ownerCallRValue(a) {
			continue
		}
		if !stableOwnerValueOperand(a) {
			return false
		}
	}
	return true
}
