package kir

import "slices"

// Only immediate calls with plain arguments can drop the callee snapshot.
// A stored function value must keep the parameter types in its KIR signature.
func cppImmediateStringCall(e Expression) string {
	if e.Op != "indirect-call" || len(e.Arguments) == 0 || len(e.cppCallTargets) != 0 || e.SnapshotArguments {
		return ""
	}
	ref := e.Arguments[0]
	if ref.Op != "function-ref" || len(ref.TypeArguments) != 0 || !cppPlainStringArguments(e.Arguments[1:]) {
		return ""
	}
	return ref.Target
}

func cppPlainStringArguments(args []Expression) bool {
	for _, a := range args {
		switch a.Op {
		case "variable", "constant", "string-literal":
		default:
			return false
		}
	}
	return true
}

// Keep the ABI of published functions, escaped references and calls that
// may need an independent value before evaluating a later argument.
func cppBorrowReadOnlyStrings(m Module) Module {
	stringParam := func(p Value) bool { return p.Type == TypeString && p.Ownership == OwnershipValue }
	if !slices.ContainsFunc(m.Functions, func(f Function) bool { return slices.ContainsFunc(f.Parameters, stringParam) }) {
		return m
	}
	fixed := map[string]bool{m.Entry: true}
	for _, export := range m.Exports {
		fixed[export.Symbol] = true
	}
	refs := make(map[string]int)
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) {
			switch e.Op {
			case "function-ref":
				refs[e.Target]++
			case "indirect-call":
				if target := cppImmediateStringCall(e); target != "" {
					refs[target]--
				}
			case "call":
				if e.SnapshotArguments || !cppPlainStringArguments(e.Arguments) {
					fixed[e.Target] = true
				}
			default:
				if e.Target != "" {
					fixed[e.Target] = true
				}
			}
		})
	}

	functions := functionMap(m)
	pure := make(map[string]bool)
	var safe func(string) bool
	safe = func(symbol string) bool {
		if ok, seen := pure[symbol]; seen {
			return ok
		}
		pure[symbol] = false // A recursive cycle needs a separate proof.
		f, ok := functions[symbol]
		if !ok || !cppPlainTextFunction(f) ||
			f.hasCPPAliasParameters() || f.hasParameterInvariants() {
			return false
		}
		for _, p := range f.Parameters {
			if p.Ownership != OwnershipValue || !(p.Type == TypeString || isRuntimeType(p.Type)) {
				return false
			}
		}
		pure[symbol] = cppStringValueBody(f.Body, f.Parameters, safe)
		return pure[symbol]
	}

	m.Functions = slices.Clone(m.Functions)
	for i := range m.Functions {
		f := &m.Functions[i]
		if fixed[f.Symbol] || refs[f.Symbol] != 0 || !slices.ContainsFunc(f.Parameters, stringParam) || !safe(f.Symbol) {
			continue
		}
		f.Parameters = slices.Clone(f.Parameters)
		for j, p := range f.Parameters {
			if p.Type == TypeString {
				f.Parameters[j].Ownership = OwnershipBorrow
			}
		}
	}
	return m
}

// Check nested helpers transitively. Calls through unknown pointers, mutable
// storage, deferred execution and explicit move operations keep value semantics.
func cppStringValueBody(body []Statement, params []Value, safe func(string) bool) bool {
	for _, s := range body {
		switch s.Op {
		case "declare", "return", "if", "block", "assign", "for", "value-update":
		default:
			return false
		}
		if s.CPPAlias != "" || s.Destructor || s.KoichiroMove || len(s.KoichiroCalls) != 0 {
			return false
		}
		for _, p := range params {
			if p.Type == TypeString && s.Name == p.Name {
				return false
			}
		}
		ok := true
		walkStatementInputs(s, func(e Expression) {
			switch e.Op {
			case "constant", "variable", "string-literal", "string-concat", "string-index", "string-len",
				"string-slice", "string-equal", "string-not-equal", "binary", "unary", "convert",
				"record-new", "record-field", "array-new", "array-index", "array-len", "select", "function-ref":
			case "call":
				ok = ok && safe(e.Target)
			case "indirect-call":
				ok = ok && safe(cppImmediateStringCall(e))
			default:
				ok = false
			}
		})
		if !ok {
			return false
		}
		for _, nested := range statementBodies(s) {
			if !cppStringValueBody(nested, params, safe) {
				return false
			}
		}
	}
	return true
}
