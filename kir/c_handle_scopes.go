package kir

import (
	"fmt"
	"maps"
)

// A dependent owner must be declared after its parent, so C++ destroys
// it first. A nested block can add or close children locally. Only an
// unconditional close in this block ends an obligation in this block.
type cHandleParents map[string]string

func (live cHandleParents) checkTransfer(name string, release bool) error {
	for child, parent := range live {
		if parent == name {
			return fmt.Errorf("cannot release or replace parent %s while dependent handle %s is live", name, child)
		}
	}
	if parent := live[name]; parent != "" && !release {
		return fmt.Errorf("dependent handle %s cannot escape or be replaced while bound to %s", name, parent)
	}
	return nil
}

func checkCHandleScopes(body []Statement, functions map[string]Function, outer cHandleParents) error {
	if len(body) == 0 {
		return nil
	}
	live := maps.Clone(outer)
	for _, s := range body {
		if s.Op == "assign" || s.Op == "declare" {
			if err := live.checkTransfer(s.Name, false); err != nil {
				return err
			}
		}
		var parent, closed string
		var inspect func(Expression, bool, OwnershipMode) error
		inspect = func(e Expression, root bool, mode OwnershipMode) error {
			if e.Op == "variable" && mode == OwnershipConsume {
				return live.checkTransfer(e.Name, false)
			}
			foreign := functions[e.Target].ForeignCPP
			if foreign != nil && foreign.CParentParameter != 0 {
				if !root || s.Op != "declare" || e.Op != "call" {
					return fmt.Errorf("dependent handle requires a direct local declaration")
				}
				arg := e.Arguments[foreign.CParentParameter-1]
				if arg.Op != "variable" {
					return fmt.Errorf("dependent handle requires a named parent")
				}
				parent = arg.Name
			}
			if root && s.Op == "discard" && e.Op == "call" && foreign != nil && foreign.CHandleRelease && e.Arguments[0].Op == "variable" {
				closed = e.Arguments[0].Name
				return live.checkTransfer(closed, true)
			}
			for i, arg := range e.Arguments {
				if err := inspect(arg, false, ownershipArgumentMode(e, i, functions)); err != nil {
					return err
				}
			}
			return nil
		}
		var err error
		visitStatementOperands(s, func(e Expression) {
			if err != nil {
				return
			}
			mode := OwnershipBorrow
			if isMoveOnly(e.Type) {
				mode = OwnershipConsume
			}
			err = inspect(e, true, mode)
		})
		if err != nil {
			return err
		}
		if parent != "" {
			if live == nil {
				live = cHandleParents{}
			}
			live[s.Name] = parent
		}
		if closed != "" {
			delete(live, closed)
		}
		for _, nested := range statementBodies(s) {
			if err := checkCHandleScopes(nested, functions, live); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkCManualHandles rejects a manually released handle that is never
// released, moved or returned after its declaration from an allocator. Every
// non-null result of that allocator would otherwise leak. Paths that do
// release it remain subject to the native checker and to the fail-stop of
// the owner's destructor.
func checkCManualHandles(body []Statement, functions map[string]Function) error {
	for i, s := range body {
		if s.Op == "declare" && s.Value != nil && s.Value.Op == "call" {
			if foreign := functions[s.Value.Target].ForeignCPP; foreign != nil && foreign.CManualRelease &&
				!consumesLocal(body[i+1:], s.Name, functions) {
				return fmt.Errorf("C handle %s from %s is never released, moved or returned; release it or select the owned release policy",
					s.Name, functions[s.Value.Target].Name)
			}
		}
		for _, nested := range statementBodies(s) {
			if err := checkCManualHandles(nested, functions); err != nil {
				return err
			}
		}
	}
	return nil
}

func consumesLocal(body []Statement, name string, functions map[string]Function) bool {
	found := false
	var inspect func(Expression, OwnershipMode)
	inspect = func(e Expression, mode OwnershipMode) {
		if e.Op == "variable" && e.Name == name && mode == OwnershipConsume {
			found = true
		}
		for i, arg := range e.Arguments {
			inspect(arg, ownershipArgumentMode(e, i, functions))
		}
	}
	for _, s := range body {
		visitStatementOperands(s, func(e Expression) {
			mode := OwnershipBorrow
			if isMoveOnly(e.Type) {
				mode = OwnershipConsume
			}
			inspect(e, mode)
		})
		for _, nested := range statementBodies(s) {
			found = found || consumesLocal(nested, name, functions)
		}
		if found {
			return true
		}
	}
	return found
}
