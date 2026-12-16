package kir

import "fmt"

// A raw scalar owner must be released within its declaring block. Only the pointee
// is a KIR value. A CppRef/CppPtr parameter can borrow it synchronously,
// but a second local alias could outlive delete.
const cppScalarNew = "new-pointer"

type cppScalarOwners map[string]bool

// The entry set is immutable for one loop. Only a function exit may drop
// an entry owner. Break, continue and ordinary iteration must preserve it.
type cppScalarFlow struct {
	live      cppScalarOwners
	loopEntry cppScalarOwners
}

func (flow cppScalarFlow) enterLoop() cppScalarFlow {
	return cppScalarFlow{live: flow.live, loopEntry: flow.live}
}

func (entry cppScalarOwners) checkBackedge(scope map[string]Type) error {
	for name := range entry {
		if _, ok := scope[name]; !ok {
			return fmt.Errorf("loop entry scalar %s must remain live for the next iteration", name)
		}
	}
	return nil
}

// Child blocks receive copies of both the visible types and the live owners.
// Deleting an owner removes it from both. An arm that exited after cleanup
// contributes no state to the continuation.
func (live cppScalarOwners) join(scope, left, right map[string]Type, leftStops, rightStops bool) error {
	for name := range live {
		_, inLeft := left[name]
		_, inRight := right[name]
		if !leftStops && !rightStops && inLeft != inRight {
			return fmt.Errorf("scalar %s must have the same lifetime on both continuing paths", name)
		}
		if (leftStops || !inLeft) && (rightStops || !inRight) {
			delete(live, name)
			delete(scope, name)
		}
	}
	return nil
}

func (flow cppScalarFlow) check(s Statement, functions map[string]Function) error {
	live := flow.live
	if s.Op == "cpp-delete" {
		if !live[s.Name] || s.Type != "" || s.Value != nil || s.Condition != nil || len(s.Then)+len(s.Else) != 0 {
			return fmt.Errorf("delete requires a live local scalar allocated with new")
		}
		return nil
	}
	if s.Op == "break" || s.Op == "continue" {
		for name := range flow.loopEntry {
			if !live[name] {
				return fmt.Errorf("loop entry scalar %s must remain live before %s", name, s.Op)
			}
		}
		for name := range live {
			if !flow.loopEntry[name] {
				return fmt.Errorf("release iteration-local scalar %s before %s", name, s.Op)
			}
		}
		return nil
	}
	if len(live) == 0 {
		// These validators start separate control-flow scopes. A jump
		// through them must not bypass the enclosing loop's entry check.
		if len(flow.loopEntry) != 0 && (s.Op == "switch" || s.Op == "try") {
			return fmt.Errorf("cannot enter %s after releasing loop entry scalars", s.Op)
		}
		return nil
	}
	if cppScalarMoveStatement(s) {
		return nil
	}
	switch s.Op {
	case "block":
		return nil
	case "array-set", "array-update", "record-set", "value-set", "value-update":
		// The ordinary write validators check the root kind, path and RHS.
		if !cppScalarWriteTarget(s) {
			return fmt.Errorf("writes before delete require a plain scalar or aggregate destination")
		}
	case "for", "while", "if", "assign", "declare", "discard":
	default:
		return fmt.Errorf("release all live scalars before %s", s.Op)
	}
	if (s.CPPAlias != "" && s.CPPAlias != cppScalarNew) ||
		((s.Op == "assign" || s.Op == "declare") && !cppScalarLocalValue(s.Type)) {
		return fmt.Errorf("new permits only plain scalar values, aggregates or whole named owner moves without local aliases until delete")
	}
	return checkScalarInputs(s, functions)
}
