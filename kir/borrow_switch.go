package kir

import "fmt"

// Dispatch runs before any body. A miss carries the label's effects to the
// next comparison. Each match is a separate direct entry, including multiple
// labels sharing one KIR body. Keep only moved bindings in the entry snapshots.
func validateSwitchDispatch(s Statement, flow *ownershipFlow, functions map[string]Function) ([]map[string]bool, error) {
	if err := validateOwnershipValue(*s.Value, flow, functions); err != nil {
		return nil, fmt.Errorf("switch subject: %w", err)
	}
	entries := make([]map[string]bool, len(s.Cases))
	for i, c := range s.Cases {
		for j, value := range c.Values {
			if err := validateOwnershipValue(value, flow, functions); err != nil {
				return nil, fmt.Errorf("switch case %d label %d: %w", i, j, err)
			}
			for name, moved := range flow.moved {
				if moved {
					if entries[i] == nil {
						entries[i] = make(map[string]bool)
					}
					entries[i][name] = true
				}
			}
		}
	}
	// The final miss enters default wherever it appears, or exits the switch.
	return entries, nil
}

func switchCaseReturns(c SwitchCase) bool {
	return !c.Fallthrough && !containsTrap(c.Body) && blockExits(c.Body) == exitReturn
}
