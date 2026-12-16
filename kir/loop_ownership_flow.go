package kir

import "fmt"

// Preserve pre-guard availability at every backedge. The body starts with the
// guard's effects, and both break and condition-false exits carry their own
// moved state into the continuation.
func validateLoopOwnershipFlow(f Function, s Statement, flow *ownershipFlow, functions map[string]Function) error {
	head := copyMovedState(*flow)
	if err := validateOwnershipValue(*s.Condition, flow, functions); err != nil {
		return fmt.Errorf("loop condition: %w", err)
	}
	var breaks, backedges []map[string]bool
	inner := copyOwnershipFlow(*flow)
	inner.breaks = &breaks
	inner.continues = &backedges
	if err := validateOwnershipStatements(f, s.Body, &inner, functions); err != nil {
		return err
	}
	if !inner.terminated {
		backedges = append(backedges, copyMovedState(inner))
	}
	if len(s.Post) != 0 {
		// Body locals are out of scope. Neither breaks nor zero-trip exits run the post.
		post := copyOwnershipFlow(*flow)
		if len(backedges) > 0 {
			joinMovedStates(&post, backedges)
		}
		if err := validateOwnershipStatements(f, s.Post, &post, functions); err != nil {
			return fmt.Errorf("for update: %w", err)
		}
		if len(backedges) > 0 {
			backedges = []map[string]bool{copyMovedState(post)}
		}
	}
	for _, state := range backedges {
		for name, typ := range flow.types {
			if isMoveOnly(typ) && !head[name] && state[name] {
				return fmt.Errorf("loop ownership backedges require reinitializing consumed outer owner %s before the next iteration", name)
			}
		}
	}
	// Even when the body never runs, the condition may have consumed an owner.
	exits := append([]map[string]bool{copyMovedState(*flow)}, breaks...)
	joinMovedStates(flow, exits)
	return nil
}
