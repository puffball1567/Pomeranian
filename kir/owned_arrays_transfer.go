package kir

import "fmt"

func ownedArrayTransfer(op string) bool {
	return op == "dynamic-box-swap-storage" || op == "dynamic-box-transfer-range" || op == "dynamic-box-transfer" || op == "dynamic-box-transfer-all" || op == "dynamic-box-exchange"
}

// Common metadata is validated before dispatch. Both receivers are mutable
// borrows; only element owners move, so neither array binding is consumed.
func validateOwnedArrayTransfer(e Expression) error {
	count, result := 4, TypeBool
	if e.Op == "dynamic-box-swap-storage" {
		count, result = 2, TypeVoid
	} else if e.Op == "dynamic-box-transfer" {
		count = 3
	} else if e.Op == "dynamic-box-transfer-all" {
		count = 2
	}
	if len(e.Arguments) != count || e.Type != result || !isOwnedArray(e.Arguments[0].Type) || e.Arguments[1].Type != e.Arguments[0].Type {
		return fmt.Errorf("array Box transfer requires two matching owning arrays and the correct result type")
	}
	for _, index := range e.Arguments[2:] {
		if !isRuntimeInteger(index.Type) {
			return fmt.Errorf("array Box transfer positions require fixed-width integers")
		}
	}
	return nil
}

func validateOwnedArrayTransferFlow(e Expression, flow *ownershipFlow, functions map[string]Function) error {
	for i, a := range e.Arguments {
		if err := validateOwnershipExpression(a, flow, functions); err != nil {
			return err
		}
		if i < 2 {
			if root, stable := mutableOwnerRoot(a); stable {
				if err := validateOwnerNotObserved(root.Name, flow); err != nil {
					return err
				}
				if err := validateMutableBorrow(root.Name, flow); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
