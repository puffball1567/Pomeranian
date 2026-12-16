package kir

import "slices"

// A checked access followed by a selection of its payload can return a
// scalar directly. Keep the read at its original position, including when
// its index is a pointee that the following statements delete.
func cppFoldSequenceFallback(f Function, body []Statement) []Statement {
	last := len(body) - 1
	if last < 1 || body[last].Op != "return" || body[last].Value == nil {
		return body
	}
	choice := *body[last].Value
	if choice.Op != "select" || len(choice.Arguments) != 3 || !isRuntimeType(choice.Type) {
		return body
	}
	i := last - 1
	for i >= 0 && body[i].Op == "cpp-delete" {
		i--
	}
	if i < 0 {
		return body
	}
	local := body[i]
	if local.Op != "declare" || local.Value == nil || local.CPPAlias != "" || len(local.KoichiroCalls) != 0 {
		return body
	}
	field := func(e Expression, name string) bool {
		return e.Op == "record-field" && e.Name == name && len(e.Arguments) == 1 &&
			isVariableNamed(e.Arguments[0], local.Name)
	}
	if !field(choice.Arguments[0], "ok") || !field(choice.Arguments[1], "value") ||
		!cppEagerFallback(f, choice.Arguments[2]) {
		return body
	}
	read := *local.Value
	switch read.Op {
	case "dynamic-read", "dynamic-box-read":
		read.Op = "sequence-read-or"
	case "sequence-at", "dynamic-box-at":
		read.Op = "sequence-at-or"
	default:
		return body
	}
	if len(read.Arguments) != 2 || !isDynamicArray(read.Arguments[0].Type) {
		return body
	}
	read.Arguments = append(slices.Clone(read.Arguments), choice.Arguments[2])
	read.Type = choice.Type
	if isOwnedArray(read.Arguments[0].Type) {
		index := read.Arguments[1]
		if !cppScalarBorrow(*local.Value) || (index.Op != "variable" && index.Op != "constant") {
			return body
		}
	} else if !cppScalarBorrow(read) {
		return body
	}
	result := Expression{Op: "variable", Type: choice.Type, Name: local.Name}
	out := slices.Clone(body)
	out[i].Type, out[i].Value = choice.Type, &read
	out[last].Value = &result
	return out
}

// readOr evaluates the fallback eagerly. Only allow total operations on
// constants and scalar inputs passed by value. Aliases can observe cleanup,
// and calls or division may have observable effects on the unselected path.
func cppEagerFallback(f Function, e Expression) bool {
	switch e.Op {
	case "constant":
		return isInteger(e.Type) || isBoolean(e.Type)
	case "variable":
		for _, p := range f.Parameters {
			if p.Name == e.Name {
				return p.Type == e.Type && (isRuntimeInteger(p.Type) || p.Type == TypeBool) &&
					p.CPPAlias == "" && (p.Ownership == OwnershipValue || p.Ownership == OwnershipAuto)
			}
		}
	case "binary":
		if !isRuntimeInteger(e.Type) || len(e.Arguments) != 2 {
			return false
		}
		switch e.Operator {
		case "+", "-", "*", "&", "|", "^":
			return cppEagerFallback(f, e.Arguments[0]) && cppEagerFallback(f, e.Arguments[1])
		}
	}
	return false
}
