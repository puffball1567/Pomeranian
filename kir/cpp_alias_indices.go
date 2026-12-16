package kir

import (
	"slices"
	"strconv"
)

// Compute independent integer indices before materializing temporary aggregates.
// This lets the CPU overlap constant division with the stores for the receiver.
// Keep selection, bounds checks and the receiver's lifetime at the original site.
func cppScheduleAliasIndices(params []Value, body []Statement) []Statement {
	first := -1
	for i, s := range body {
		if s.Op != "declare" {
			break
		}
		if root := cppLocalTemporaryRoot(s); root != nil && root != s.Value {
			first = i
			break
		}
	}
	if first < 0 {
		return body
	}

	// At function entry, only by-value parameters have private storage. Stop
	// tracking a name as soon as it might be passed by reference or aliased.
	private := map[string]bool{}
	used := map[string]bool{}
	for _, p := range params {
		used[p.Name] = true
		if isRuntimeInteger(p.Type) && p.CPPAlias == "" && (p.Ownership == OwnershipAuto || p.Ownership == OwnershipValue) {
			private[p.Name] = true
		}
	}
	for _, s := range body {
		used[s.Name] = true
	}
	for _, s := range body[:first] {
		if s.Value != nil {
			discardExposedIndexInputs(*s.Value, private)
			if s.CPPAlias == "" && isRuntimeInteger(s.Type) {
				private[s.Name] = true
			}
		}
	}

	var early, rewritten []Statement
	next := 0
	schedule := func(index Expression) (Expression, bool) {
		if !cppIndependentIndex(index, private) {
			return index, false
		}
		for {
			name := "@index" + strconv.Itoa(next)
			next++
			if !used[name] {
				early = append(early, Statement{Op: "declare", Name: name, Type: index.Type, ReadOnly: true, Value: &index})
				return Expression{Op: "variable", Name: name, Type: index.Type}, true
			}
		}
	}
	for i := first; i < len(body); i++ {
		s := body[i]
		root := cppLocalTemporaryRoot(s)
		if s.Op != "declare" || root == nil || root == s.Value {
			break
		}
		// Inspect the whole initializer first. Its factory or a sibling
		// index can take a reference to the input and change its value.
		discardExposedIndexInputs(*s.Value, private)
		if path := cppMapAliasIndices(s.Value, root, schedule); path != s.Value {
			if rewritten == nil {
				rewritten = slices.Clone(body)
			}
			rewritten[i].Value = path
		}
	}
	if rewritten == nil {
		return body
	}
	return slices.Insert(rewritten, first, early...)
}

// Copy the projection spine only where a subscript has changed. The incoming
// module can be reused by other emitters or serialized after C++ generation.
func cppMapAliasIndices(e, root *Expression, schedule func(Expression) (Expression, bool)) *Expression {
	if e == root {
		return e
	}
	parent := cppMapAliasIndices(&e.Arguments[0], root, schedule)
	var args []Expression
	if parent != &e.Arguments[0] {
		args = slices.Clone(e.Arguments)
		args[0] = *parent
	}
	for j, index := range e.Arguments[1:] {
		if index.Op != "binary" {
			continue
		}
		if replacement, ok := schedule(index); ok {
			if args == nil {
				args = slices.Clone(e.Arguments)
			}
			args[j+1] = replacement
		}
	}
	if args == nil {
		return e
	}
	path := *e
	path.Arguments = args
	return &path
}

// Scalar binary operands are evaluated by value. All other uses of a
// variable conservatively invalidate its eligibility, including address-taking.
func discardExposedIndexInputs(e Expression, private map[string]bool) {
	if e.Op == "variable" {
		delete(private, e.Name)
	}
	for _, a := range e.Arguments {
		if e.Op != "binary" || a.Op != "variable" {
			discardExposedIndexInputs(a, private)
		}
	}
}

func cppIndependentIndex(e Expression, private map[string]bool) bool {
	if e.Op != "binary" || (e.Operator != "%" && e.Operator != "/") || len(e.Arguments) != 2 {
		return false
	}
	x, divisor := e.Arguments[0], e.Arguments[1]
	width, signed := integerTypeWidth(e.Type)
	if width == 0 || signed || x.Op != "variable" || !private[x.Name] {
		return false
	}
	n, ok := cppUnsignedLiteral(divisor, width)
	return ok && n != 0
}
