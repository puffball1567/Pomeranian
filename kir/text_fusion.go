package kir

import "slices"

// Split and join visit the same non-overlapping matches as replaceAll for
// a nonempty delimiter. An empty delimiter instead splits between bytes.
// Only fold literal separators so no evaluation or later read is lost.
func cppSplitReplacement(split, glue Expression) (Expression, bool) {
	if split.Op != "string-split" || len(split.Arguments) != 2 ||
		split.Arguments[1].Op != "string-literal" || split.Arguments[1].Value == "" ||
		glue.Op != "string-literal" || !cppReadOnlyOperand(split) {
		return Expression{}, false
	}
	return Expression{Op: "string-replace-all", Type: TypeString,
		Arguments: []Expression{split.Arguments[0], split.Arguments[1], glue}}, true
}

// Match the terminal pair "fields = split(...); return join(fields, ...)".
// No intermediate array is observable. Never change the checked source KIR.
func cppFuseTextTail(body []Statement, functions map[string]Function) []Statement {
	n := len(body)
	if n < 2 {
		return body
	}
	decl, ret := body[n-2], body[n-1]
	if decl.Op != "declare" || decl.Value == nil || decl.CPPAlias != "" || decl.Destructor ||
		decl.Type != DynamicArrayType(TypeString) || ret.Op != "return" || ret.Value == nil {
		return body
	}
	join := cppForwardTextCall(*ret.Value, functions)
	if join.Op != "string-join" || len(join.Arguments) != 2 ||
		join.Arguments[0].Op != "variable" || join.Arguments[0].Name != decl.Name {
		return body
	}
	split := cppForwardTextCall(*decl.Value, functions)
	replacement, ok := cppSplitReplacement(split, join.Arguments[1])
	if !ok {
		return body
	}
	ret.Value = &replacement
	return append(slices.Clone(body[:n-2]), ret)
}

// Handle nested method calls and imported functions such as join(split(...)).
// Resolve at most one inner wrapper. Unknown calls keep their original staging.
func cppTextExpression(e Expression, functions map[string]Function) Expression {
	if e.Op != "call" && e.Op != "string-join" {
		return e
	}
	original := e
	if len(e.Arguments) > 0 && e.Arguments[0].Op == "call" {
		inner := cppForwardTextCall(e.Arguments[0], functions)
		if inner.Op == "string-split" {
			e.Arguments = slices.Clone(e.Arguments)
			e.Arguments[0] = inner
		}
	}
	op := cppForwardTextCall(e, functions)
	if op.Op == "string-join" && len(op.Arguments) == 2 {
		if replacement, ok := cppSplitReplacement(op.Arguments[0], op.Arguments[1]); ok {
			return replacement
		}
	}
	if op.Op == "call" {
		return original
	}
	return op
}

func cppEraseByte(e Expression) bool {
	return e.Op == "string-replace-all" && len(e.Arguments) == 3 &&
		e.Arguments[1].Op == "string-literal" && len(e.Arguments[1].Value) == 2 &&
		e.Arguments[2].Op == "string-literal" && e.Arguments[2].Value == ""
}
