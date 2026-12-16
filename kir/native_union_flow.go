package kir

import (
	"fmt"
	"maps"
	"slices"
)

type nativeUnionState struct {
	active   string
	readOnly bool
}

// A native union has no runtime tag. Limit access to local storage whose active
// member follows from initialization and ordered writes on every incoming path.
func validateNativeUnionLocals(m Module, functions map[string]Function) error {
	if !moduleUsesType(m, isNativeUnion) {
		return nil
	}
	checker := nativeUnionCheck{functions: functions}
	for _, f := range m.Functions {
		if typeUses(f.Result, isNativeUnion) {
			return fmt.Errorf("native unions require local storage and cannot be returned")
		}
		for _, p := range f.Parameters {
			if typeUses(p.Type, isNativeUnion) {
				return fmt.Errorf("native unions require local storage and cannot be passed as parameters")
			}
		}
		if _, err := checker.block(f.Body, map[string]nativeUnionState{}, nativeUnionTransfers{}); err != nil {
			return fmt.Errorf("KIR function %s: %w", f.Name, err)
		}
	}
	return nil
}

type nativeUnionCheck struct {
	lowerCopies bool
	functions   map[string]Function
}

type nativeUnionTransfers struct {
	breaks    *nativeUnionJoin
	continues *nativeUnionJoin
	throws    *nativeUnionJoin
}

func (c nativeUnionCheck) block(body []Statement, state map[string]nativeUnionState, transfers nativeUnionTransfers) ([]Statement, error) {
	if c.lowerCopies {
		body = slices.Clone(body)
	}
	for i := range body {
		s := &body[i]
		if s.Op == "while" || s.Op == "for" {
			if err := c.loop(s, state, transfers.throws); err != nil {
				return nil, err
			}
			continue
		}
		// Inputs may throw before the statement updates a union's active member.
		if transfers.throws != nil && statementMayRaiseSourceError(*s, c.mayRaiseSourceError) {
			transfers.throws.add(state)
		}
		if err := checkNativeUnionStatement(*s, state); err != nil {
			return nil, err
		}
		if c.lowerCopies && nativeUnionCopy(*s) {
			*s = lowerNativeUnionCopy(*s, state[s.Name].active)
		}
		switch s.Op {
		case "break":
			if transfers.breaks != nil {
				transfers.breaks.add(state)
			}
		case "continue":
			if transfers.continues != nil {
				transfers.continues.add(state)
			}
		case "block":
			inner := maps.Clone(state)
			if err := c.branch(&s.Body, inner, transfers); err != nil {
				return nil, err
			}
			for name := range state {
				state[name] = inner[name]
			}
		case "if":
			then, otherwise := maps.Clone(state), maps.Clone(state)
			if err := c.branch(&s.Then, then, transfers); err != nil {
				return nil, err
			}
			if err := c.branch(&s.Else, otherwise, transfers); err != nil {
				return nil, err
			}
			join := nativeUnionJoin{scope: state}
			if blockExits(s.Then)&exitNext != 0 {
				join.add(then)
			}
			if blockExits(s.Else)&exitNext != 0 {
				join.add(otherwise)
			}
			join.apply()
		case "try":
			if err := c.tryBranches(s, state, transfers); err != nil {
				return nil, err
			}
		case "switch":
			if err := c.switchCases(s, state, transfers); err != nil {
				return nil, err
			}
		}
	}
	return body, nil
}

func (c nativeUnionCheck) branch(body *[]Statement, state map[string]nativeUnionState, transfers nativeUnionTransfers) error {
	checked, err := c.block(*body, state, transfers)
	if err == nil && c.lowerCopies {
		*body = checked
	}
	return err
}

func checkNativeUnionStatement(s Statement, state map[string]nativeUnionState) error {
	if typeUses(s.Type, isNativeUnion) {
		fields, ok := NativeUnionFields(s.Type)
		if !ok || (s.Op != "declare" && s.Op != "assign") {
			return fmt.Errorf("native union requires a local declaration")
		}
		entry := nativeUnionState{readOnly: s.ReadOnly}
		if s.Op == "assign" {
			destination, exists := state[s.Name]
			if !exists || destination.readOnly {
				return fmt.Errorf("native union copy requires a mutable local destination")
			}
			if !nativeUnionCopy(s) {
				return fmt.Errorf("native union assignment requires a matching local source")
			}
			entry = destination
		}
		switch {
		case nativeUnionCopy(s):
			source, ok := state[s.Value.Name]
			if !ok || source.active == "" {
				return fmt.Errorf("native union copy source %s has no proven active member", s.Value.Name)
			}
			entry.active = source.active
		case s.Value == nil:
			if s.ReadOnly {
				return fmt.Errorf("immutable native union requires an initializer")
			}
		case s.Value.Op == "native-union-value-init":
			entry.active = fields[0].Name
		case s.Value.Op == "native-union-new":
			if err := checkNativeUnionUse(s.Value.Arguments[0], state); err != nil {
				return err
			}
			entry.active = s.Value.Name
		default:
			return fmt.Errorf("native union initializer requires braces with at most one named member")
		}
		state[s.Name] = entry
		return nil
	}
	if s.Op == "discard" && s.Value != nil && s.Value.Op == "native-union-write" {
		name := s.Value.Arguments[0].Name
		entry, ok := state[name]
		if !ok || entry.readOnly {
			return fmt.Errorf("native union member assignment requires a mutable local")
		}
		if err := checkNativeUnionUse(s.Value.Arguments[1], state); err != nil {
			return err
		}
		entry.active = s.Value.Name
		state[name] = entry
		return nil
	}
	for _, value := range []*Expression{s.Value, s.Condition} {
		if value != nil {
			if err := checkNativeUnionUse(*value, state); err != nil {
				return err
			}
		}
	}
	for _, index := range statementIndices(s) {
		if err := checkNativeUnionUse(index, state); err != nil {
			return err
		}
	}
	for _, branch := range s.Cases {
		for _, value := range branch.Values {
			if err := checkNativeUnionUse(value, state); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkNativeUnionUse(e Expression, state map[string]nativeUnionState) error {
	if e.Op == "native-union-read" {
		if state[e.Arguments[0].Name].active != e.Name {
			return fmt.Errorf("native union member %q is not proven active", e.Name)
		}
		return nil
	}
	if typeUses(e.Type, isNativeUnion) || e.Op == "native-union-write" {
		return fmt.Errorf("native union values require local storage and direct named member access")
	}
	if e.Op != "layout-size" && e.Op != "layout-align" && e.Op != "layout-offset" {
		for _, t := range e.TypeArguments {
			if typeUses(t, isNativeUnion) {
				return fmt.Errorf("native union type arguments require a layout query")
			}
		}
	}
	for _, argument := range e.Arguments {
		if err := checkNativeUnionUse(argument, state); err != nil {
			return err
		}
	}
	return nil
}
