package kir

func stagedReadOnlyOwnedArray(e Expression) bool {
	return ownedArrayClone(e.Op) || ownedArrayComparison(e.Op) || ownedArrayValueAccess(e.Op) ||
		e.Op == "dynamic-box-read" || ownedSequenceFallback(e) || readOnlyOwnedArrayCallback(e)
}

func readOnlyOwnedArrayCallback(e Expression) bool {
	return ownedArrayCallback(e.Op) && !ownedArrayMutation(e.Op)
}

// Callback environments are evaluated before an eager seed or fallback.
// Other callbacks use the stored operand order directly.
func arrayCallbackOrder(e Expression) []int {
	order := make([]int, 0, len(e.Arguments))
	for i := range e.Arguments {
		if (ownedArrayFold(e.Op) || arrayAlgorithmArity(e.Op) == 3) && i == 2 {
			continue
		}
		order = append(order, i)
	}
	if (ownedArrayFold(e.Op) || arrayAlgorithmArity(e.Op) == 3) && len(e.Arguments) > 2 {
		order = append(order, 2)
	}
	return order
}

// Each operand is materialized separately. A stable input root remains borrowed
// through the operation, but borrows used to construct independent temporaries
// finish before the next stage. Preserve their strongest use for outer calls
// whose operands may not have the same sequencing guarantee.
func stagedOwnedArrayCallbackUses(e Expression, functions map[string]Function,
	visit func(Expression, OwnershipMode, map[string]OwnershipMode) error) (map[string]OwnershipMode, error) {
	combined := map[string]OwnershipMode{}
	root, stable := mutableOwnerRoot(e.Arguments[0])
	for _, i := range arrayCallbackOrder(e) {
		local := map[string]OwnershipMode{}
		if i != 0 && stable {
			local[root.Name] = OwnershipBorrow
		}
		if err := visit(e.Arguments[i], ownershipArgumentMode(e, i, functions), local); err != nil {
			return nil, err
		}
		for name, mode := range local {
			prior := combined[name]
			switch {
			case prior == OwnershipConsume || mode == OwnershipConsume:
				combined[name] = OwnershipConsume
			case prior == OwnershipBorrowMut || mode == OwnershipBorrowMut:
				combined[name] = OwnershipBorrowMut
			case prior == OwnershipBorrow || mode == OwnershipBorrow:
				combined[name] = OwnershipBorrow
			}
		}
	}
	return combined, nil
}
