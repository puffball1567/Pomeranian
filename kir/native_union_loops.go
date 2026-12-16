package kir

import "maps"

func (c nativeUnionCheck) loop(s *Statement, state map[string]nativeUnionState, throws *nativeUnionJoin) error {
	// Even a disabled body is checked and lowered, without contributing exits.
	constant := s.Condition.Op == "constant"
	if constant && s.Condition.Value == "false" {
		_, err := c.iteration(s, state, nativeUnionTransfers{})
		return err
	}
	head, err := c.loopHeader(s, state)
	if err != nil {
		return err
	}
	if err := checkNativeUnionStatement(*s, head); err != nil {
		return err
	}
	if throws != nil && statementMayRaiseSourceError(*s, c.mayRaiseSourceError) {
		throws.add(head)
	}

	exits := nativeUnionJoin{scope: state}
	if !constant || s.Condition.Value != "true" {
		exits.add(head)
	}
	if _, err := c.iteration(s, head, nativeUnionTransfers{breaks: &exits, throws: throws}); err != nil {
		return err
	}
	exits.apply()
	return nil
}

// Join only the paths that reach the update. An early break bypasses it,
// and a continue still runs it after leaving the body scope.
func (c nativeUnionCheck) iteration(s *Statement, head map[string]nativeUnionState, transfers nativeUnionTransfers) (map[string]nativeUnionState, error) {
	incoming := nativeUnionJoin{scope: head}
	transfers.continues = &incoming
	tail := maps.Clone(head)
	if err := c.branch(&s.Body, tail, transfers); err != nil {
		return nil, err
	}
	if blockExits(s.Body)&exitNext != 0 {
		incoming.add(tail)
	}
	if len(s.Post) != 0 {
		post := incoming.joined
		var throws *nativeUnionJoin
		if post == nil {
			// Still check unreachable syntax, but do not publish its effects.
			post = maps.Clone(head)
		} else {
			throws = transfers.throws
		}
		if err := c.branch(&s.Post, post, nativeUnionTransfers{throws: throws}); err != nil {
			return nil, err
		}
	}
	return incoming.joined, nil
}

func (c nativeUnionCheck) loopHeader(s *Statement, entry map[string]nativeUnionState) (map[string]nativeUnionState, error) {
	head := maps.Clone(entry)
	if len(head) == 0 {
		return head, nil
	}

	// Writes that preserve the incoming member cannot affect any backedge.
	stable := maps.Clone(entry)
	forgetChangedUnionMembers(*s, stable)
	trial := c
	trial.lowerCopies = false
	for !maps.Equal(head, stable) {
		backedges := nativeUnionJoin{scope: head}
		backedges.add(head)
		tail, err := trial.iteration(s, head, nativeUnionTransfers{})
		if err != nil {
			return nil, err
		}
		if tail != nil {
			backedges.add(tail)
		}
		if maps.Equal(head, backedges.joined) {
			break
		}
		// A fact can only move from a known member to unknown. No trial
		// edits the statement tree or publishes a break or throw outside it.
		head = backedges.joined
	}
	return head, nil
}

// Retain the incoming facts that every direct write in the loop preserves.
func forgetChangedUnionMembers(s Statement, state map[string]nativeUnionState) {
	var local, writtenMember string
	switch {
	case s.Op == "discard" && s.Value != nil && s.Value.Op == "native-union-write":
		local, writtenMember = s.Value.Arguments[0].Name, s.Value.Name
	case nativeUnionCopy(s) && s.Op == "assign" && s.Name != s.Value.Name:
		local = s.Name
	}
	if entry, ok := state[local]; ok && entry.active != writtenMember {
		entry.active = ""
		state[local] = entry
	}
	for _, nested := range statementBodies(s) {
		for _, child := range nested {
			forgetChangedUnionMembers(child, state)
		}
	}
}
