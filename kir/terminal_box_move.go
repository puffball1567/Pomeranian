package kir

import "slices"

// When both exits start by transferring the same Box, emit one move. Evaluate
// the guard first, since it can inspect the owner. Only combine terminal arms
// so the destination is destroyed at the same point on either path.
func cppFoldTerminalBoxMove(body []Statement) []Statement {
	i := len(body) - 1
	if i < 0 {
		return body
	}
	if body[i].Op == "return" {
		i -= 2
	}
	if i < 0 || body[i].Op != "if" {
		return body
	}
	branch := body[i]
	if branch.Condition == nil || branch.Condition.Type != TypeBool {
		return body
	}
	if i+1 < len(body) {
		if len(branch.Else) != 0 {
			return body
		}
		branch.Else = body[i+1:]
	}
	transfer := func(arm []Statement) bool {
		if len(arm) != 2 || arm[1].Op != "return" || arm[1].Value == nil {
			return false
		}
		s := arm[0]
		return s.Op == "declare" && s.ReadOnly && isOwnedScalar(s.Type) &&
			cppScalarMoveStatement(s) && !s.KoichiroMove && !s.KoichiroAdopts &&
			!s.KoichiroArena && !s.KoichiroArenaAlloc && len(s.KoichiroCalls) == 0
	}
	if !transfer(branch.Then) || !transfer(branch.Else) ||
		branch.Then[0].Value.Name != branch.Else[0].Value.Name {
		return body
	}
	// Emitter-local keys cannot collide with source or KIR names.
	guard := Statement{Op: "declare", Name: "@exitGuard", Type: TypeBool, ReadOnly: true, Value: branch.Condition}
	common := branch.Then[0]
	common.Name = "@exitOwner"
	result := func(arm []Statement) []Statement {
		var rewrite func(Expression) Expression
		rewrite = func(e Expression) Expression {
			if isVariableNamed(e, arm[0].Name) {
				e.Name = common.Name
			}
			e.Arguments = slices.Clone(e.Arguments)
			for i, arg := range e.Arguments {
				e.Arguments[i] = rewrite(arg)
			}
			return e
		}
		ret := arm[1]
		value := rewrite(*ret.Value)
		ret.Value = &value
		return []Statement{ret}
	}
	branch.Condition = &Expression{Op: "variable", Name: guard.Name, Type: guard.Type}
	branch.Then, branch.Else = result(branch.Then), result(branch.Else)
	return append(slices.Clone(body[:i]), guard, common, branch)
}
