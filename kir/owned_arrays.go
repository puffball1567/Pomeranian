package kir

import (
	"fmt"
	"strings"
)

// Owned arrays transfer their vector and element owners as one value.
func ownedArrayPayload(t Type) (Type, bool) {
	element, ok := strings.CutPrefix(string(t), "dynamic:")
	if !ok {
		return "", false
	}
	return ownedScalarElement(Type(element))
}
func isOwnedArray(t Type) bool { _, ok := ownedArrayPayload(t); return ok }
func ownedArrayExtraction(op string) bool {
	return op == "dynamic-box-pop" || op == "dynamic-box-shift" || op == "dynamic-box-remove"
}
func ownedArrayMutation(op string) bool {
	return ownedArrayPredicatePartition(op) || ownedArraySplice(op) || ownedArrayRangeMutation(op) || ownedArraySort(op) || op == "dynamic-box-transform" || op == "dynamic-box-retain" || ownedArrayInsert(op) || op == "dynamic-box-write" || op == "dynamic-box-replace" || ownedArrayExtraction(op) || ownedArrayLayout(op) || ownedArrayTransfer(op) || op == "dynamic-box-reserve"
}
func ownedArrayAccess(op string) bool {
	return ownedArrayClone(op) || ownedArrayComparison(op) || ownedArrayValueAccess(op) || ownedArrayCallback(op) || op == "dynamic-box-read" || ownedArrayStorage(op) || ownedArrayMutation(op)
}
func ownedArrayExpression(e Expression) bool {
	if ownedArrayAccess(e.Op) {
		return true
	}
	switch e.Op {
	case "dynamic-new", "dynamic-append", "dynamic-concat", "dynamic-reversed", "dynamic-slice":
		return isOwnedArray(e.Type)
	case "dynamic-len", "sequence-at-or", "sequence-read-or":
		return len(e.Arguments) > 0 && isOwnedArray(e.Arguments[0].Type)
	}
	return false
}
func ownedArrayFactory(e Expression) bool {
	return isOwnedArray(e.Type) && (ownedArrayExpression(e) || e.Op == "call" || e.Op == "select")
}
func ownedArrayArgumentMode(e Expression, i int) OwnershipMode {
	if ownedArraySplice(e.Op) {
		if i == 0 {
			return OwnershipBorrowMut
		}
		if i >= 3 {
			return OwnershipConsume
		}
		return OwnershipBorrow
	}

	if ownedArrayRangeMutation(e.Op) && i == 0 {
		return OwnershipBorrowMut
	}
	if ownedArrayTransfer(e.Op) && i < 2 {
		return OwnershipBorrowMut
	}
	if ownedArrayCallback(e.Op) {
		if i == 0 && ownedArrayMutation(e.Op) {
			return OwnershipBorrowMut
		}
		return OwnershipBorrow
	}
	if ownedArrayInsert(e.Op) {
		if i == 0 {
			return OwnershipBorrowMut
		}
		if i == len(e.Arguments)-1 {
			return OwnershipConsume
		}
		return OwnershipBorrow
	}
	switch e.Op {
	case "dynamic-new", "dynamic-append", "dynamic-concat":
		return OwnershipConsume
	case "dynamic-reversed", "dynamic-slice":
		if i == 0 {
			return OwnershipConsume
		}
	case "dynamic-box-write", "dynamic-box-replace", "dynamic-box-pop", "dynamic-box-shift", "dynamic-box-remove", "dynamic-box-swap", "dynamic-box-move", "dynamic-box-clear", "dynamic-box-truncate", "dynamic-box-reserve":
		if i == 0 {
			return OwnershipBorrowMut
		}
		if i == 2 && e.Op == "dynamic-box-replace" {
			return OwnershipConsume
		}
	}
	return OwnershipBorrow
}
func validateOwnedArrayAccess(e Expression) error {
	return validateOwnedArrayAccessForFunction(Function{}, e)
}

func validateOwnedArrayAccessForFunction(function Function, e Expression) error {
	if !ownedArrayAccess(e.Op) || e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("array Box access requires operands without unrelated metadata")
	}
	if ownedArrayClone(e.Op) {
		return validateOwnedArrayClone(e)
	}
	if ownedArraySplice(e.Op) {
		return validateOwnedArraySplice(e)
	}
	if ownedArrayRangeMutation(e.Op) {
		return validateOwnedArrayRange(e)
	}
	if ownedArrayComparison(e.Op) {
		return validateOwnedArrayComparison(e)
	}
	if ownedArrayValueAccess(e.Op) {
		return validateOwnedArrayValueAccess(e)
	}
	if ownedArrayCallback(e.Op) {
		return validateOwnedArrayCallbackForFunction(function, e)
	}
	if ownedArrayInsert(e.Op) {
		return validateOwnedArrayInsert(e)
	}
	if ownedArrayTransfer(e.Op) {
		return validateOwnedArrayTransfer(e)
	}
	if ownedArrayStorage(e.Op) {
		return validateOwnedArrayStorage(e)
	}
	if ownedArrayLayout(e.Op) {
		return validateOwnedArrayLayout(e)
	}
	count := 3
	if e.Op == "dynamic-box-read" || e.Op == "dynamic-box-remove" {
		count = 2
	}
	if e.Op == "dynamic-box-pop" || e.Op == "dynamic-box-shift" {
		count = 1
	}
	if len(e.Arguments) != count {
		return fmt.Errorf("array Box access requires operands without unrelated metadata")
	}
	payload, ok := ownedArrayPayload(e.Arguments[0].Type)
	if !ok || count > 1 && !isRuntimeInteger(e.Arguments[1].Type) {
		return fmt.Errorf("array Box access requires Array<Box<T>> and a fixed-width integer index")
	}
	if e.Op == "dynamic-box-read" || ownedArrayExtraction(e.Op) {
		if e.Type != dynamicArrayResult(payload) {
			return fmt.Errorf("array Box reads and extraction return an independent checked scalar payload")
		}
		return nil
	}
	expected := payload
	if e.Op == "dynamic-box-replace" {
		expected = OwnedScalarType(payload)
	}
	if e.Type != TypeBool || e.Arguments[2].Type != expected {
		return fmt.Errorf("array Box mutation requires a matching payload/owner and boolean result")
	}
	return nil
}
