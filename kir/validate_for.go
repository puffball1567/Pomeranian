package kir

import "fmt"

// Array writes, destructuring and conditional calls can introduce blocks,
// private temporaries and branches. A post cannot transfer control out of the
// loop or introduce a binding visible in its condition or body.
func validateForActions(actions []Statement, nested bool) error {
	for _, action := range actions {
		switch action.Op {
		case "assign", "discard", "array-set", "array-update", "record-set", "value-set", "value-update":
		case "declare":
			if !nested {
				return fmt.Errorf("invalid for update %q", action.Op)
			}
		case "block", "if":
			for _, child := range statementBodies(action) {
				if err := validateForActions(child, true); err != nil {
					return err
				}
			}
		default:
			return fmt.Errorf("invalid for update %q", action.Op)
		}
	}
	return nil
}

func validateForPost(function Function, actions []Statement, scope map[string]Type, functions map[string]Function, intrinsics map[string]Intrinsic, entry cppScalarFlow) error {
	if err := validateForActions(actions, false); err != nil {
		return err
	}
	_, err := validateStatementBlock(function, actions, copyScope(scope), functions, intrinsics, false, false, false, entry)
	return err
}
