package kir

// A named receiver or field chain needs no temporary storage. Reject
// selectors and calls here because their evaluation could create a copy.
func cppNamedReceiver(e Expression) bool {
	for e.Op == "record-field" && len(e.Arguments) == 1 {
		e = e.Arguments[0]
	}
	return e.Op == "variable" && len(e.Arguments) == 0
}

func cppScalarBorrow(e Expression) bool {
	if len(e.Arguments) == 0 || !cppNamedReceiver(e.Arguments[0]) {
		return false
	}
	receiver := e.Arguments[0]
	switch e.Op {
	case "record-field":
		return len(e.Arguments) == 1 && isRecord(receiver.Type)
	case "owned-read", "owned-write":
		payload, ok := ownedScalarElement(receiver.Type)
		return ok && nativeAggregateScalar(payload)
	case "dynamic-len":
		return isDynamicArray(receiver.Type)
	case "dynamic-box-empty", "dynamic-box-capacity":
		return isOwnedArray(receiver.Type)
	case "dynamic-read":
		// A later effect would force a full vector snapshot.
		element, ok := DynamicArrayInfo(receiver.Type)
		return ok && cppScalarLocalValue(element) && len(e.Arguments) == 2 && cppReadOnlyOperand(e.Arguments[1])
	case "sequence-at", "sequence-read-or", "sequence-at-or":
		if ownedSequenceFallback(e) {
			payload, _ := ownedArrayPayload(receiver.Type)
			return nativeAggregateScalar(payload)
		}
		element, ok := DynamicArrayInfo(receiver.Type)
		return ok && cppScalarLocalValue(element) && cppCanBorrowArrayInput(e, 0)
	}
	if ownedArrayTransfer(e.Op) {
		return len(e.Arguments) >= 2 && cppNamedReceiver(e.Arguments[1]) &&
			e.Arguments[1].Type == receiver.Type && isOwnedArray(receiver.Type) && cppScalarOwner(receiver.Type)
	}
	// Extraction creates a new vector. In-place ranges only change existing slots.
	inPlace := ownedArrayRangeMutation(e.Op) && e.Op != "dynamic-box-extract-range"
	if e.Op == "dynamic-box-read" || e.Op == "dynamic-box-at" || ownedArrayCoreMutation(e.Op) || inPlace {
		payload, ok := ownedArrayPayload(receiver.Type)
		// Owned vectors always bind by reference. Their index and value
		// operands are staged separately under the ownership checks.
		return ok && nativeAggregateScalar(payload)
	}
	return false
}
