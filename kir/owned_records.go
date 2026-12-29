package kir

// Owned records initially support direct scalar owners alongside ordinary
// copyable fields. Nested owning aggregates and named-record partial moves need their own
// lifetime model and are deliberately not valid value-storage elements.
func isOwnedRecord(typ Type) bool {
	// Classify the current record from its cached shape. Field validation
	// and the ownership rules for nested aggregates remain separate.
	fields, ok := storageRecordFields(typ)
	if !ok {
		return false
	}
	for _, field := range fields {
		if isOwnedScalar(field.Type) || isOwnedArray(field.Type) {
			return true
		}
	}
	return false
}

func isMoveOnly(typ Type) bool {
	return isOwnedArray(typ) || isOwnedScalar(typ) || isOwnedRecord(typ) || isNativeObject(typ) || isBoundedBox(typ)
}

func moduleUsesOwnedRecords(module Module) bool {
	for _, typ := range moduleRecordTypes(module) {
		if isOwnedRecord(typ) {
			return true
		}
	}
	return false
}

// A projection observes its base. Independent temporary bases carry their own
// construction/selection transfers; named-record field consumption is rejected
// separately.
func ownershipArgumentMode(e Expression, index int, functions map[string]Function) OwnershipMode {
	if borrowedArrayAlgorithm(e.Op) {
		if p, ok := borrowedArrayParameter(e, index, functions); ok {
			return p.Ownership
		}
		return OwnershipBorrow
	}
	if ownedArrayExpression(e) {
		return ownedArrayArgumentMode(e, index)
	}
	if e.Op == "select" && index > 0 && ownerSelectionType(e.Type) {
		return OwnershipConsume
	}
	if e.Op == "call" {
		if functions[e.Target].writableCBuffer(index) {
			return OwnershipBorrowMut
		}
		return functions[e.Target].Parameters[index].Ownership
	}
	if e.Op == "intrinsic" && e.Intrinsic == CPPMoveIntrinsic ||
		(e.Op == "record-new" || e.Op == "record-merge") && isMoveOnly(e.Arguments[index].Type) {
		return OwnershipConsume
	}
	return OwnershipBorrow
}
