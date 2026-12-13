package kir

// The subject is evaluated once before dispatch and contributes its ownership
// effects to every direct entry, case label and no-match exit.
// Each case can be entered directly from dispatch or from its predecessor's
// fallthrough. Only breaks and normal case exits reach the switch continuation;
// returns, throws and loop continues do not contribute availability there.
func validateSwitchOwnershipFlow(f Function, s Statement, flow *ownershipFlow, functions map[string]Function) error {
	entries, err := validateSwitchDispatch(s, flow, functions)
	if err != nil {
		return err
	}
	var exits []map[string]bool
	var fallthroughState map[string]bool
	hasDefault := false
	for i, c := range s.Cases {
		direct := entries[i]
		if c.Default {
			hasDefault = true
			direct = flow.moved
		}
		inner := copyOwnershipFlow(*flow)
		joinMovedStates(&inner, []map[string]bool{direct, fallthroughState})
		inner.breaks = &exits
		if err := validateOwnershipStatements(f, c.Body, &inner, functions); err != nil {
			return err
		}
		fallthroughState = nil
		if switchCaseReturns(c) {
			continue
		}
		if !inner.terminated {
			if c.Fallthrough {
				fallthroughState = copyMovedState(inner)
			} else {
				exits = append(exits, copyMovedState(inner))
			}
		}
	}
	if !hasDefault {
		exits = append(exits, copyMovedState(*flow))
	}
	if len(exits) == 0 {
		flow.terminated = true
		return nil
	}
	joinMovedStates(flow, exits)
	return nil
}

func copyMovedState(flow ownershipFlow) map[string]bool {
	state := make(map[string]bool, len(flow.moved))
	for name, moved := range flow.moved {
		state[name] = moved
	}
	return state
}

func joinMovedStates(flow *ownershipFlow, states []map[string]bool) {
	for name := range flow.types {
		moved := false
		for _, state := range states {
			moved = moved || state[name]
		}
		flow.moved[name] = moved
	}
}
