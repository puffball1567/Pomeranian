package kir

import (
	"maps"
	"slices"
	"strings"
)

func cppCallTargetsComment(targets []string) string {
	return "// @calls(" + strings.Join(targets, ", ") + ")"
}

// Keep the declared set on the indirect call's snapshot, where the native
// checker sees the pointer being invoked. Source evaluation order is unchanged.
func cppCallTargetBody(body []Statement, active map[string][]string) []Statement {
	if len(body) == 0 {
		return body
	}
	active = maps.Clone(active)
	body = slices.Clone(body)
	var apply func(Expression) Expression
	apply = func(e Expression) Expression {
		e.Arguments = slices.Clone(e.Arguments)
		for i := range e.Arguments {
			e.Arguments[i] = apply(e.Arguments[i])
		}
		if (e.Op == "indirect-call" || e.Op == "optional-call") && e.Arguments[0].Op == "variable" {
			e.cppCallTargets = active[e.Arguments[0].Name]
		}
		return e
	}
	for i, s := range body {
		s = mapStatementExpressions(s, apply)
		s.Then = cppCallTargetBody(s.Then, active)
		s.Else = cppCallTargetBody(s.Else, active)
		s.Body = cppCallTargetBody(s.Body, active)
		s.Post = cppCallTargetBody(s.Post, active)
		for j := range s.Cases {
			s.Cases[j].Body = cppCallTargetBody(s.Cases[j].Body, active)
		}
		if len(s.KoichiroCalls) != 0 {
			if active == nil {
				active = make(map[string][]string)
			}
			active[s.Name] = s.KoichiroCalls
		}
		body[i] = s
	}
	return body
}
