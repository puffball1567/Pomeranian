package kir

import "fmt"

// A local alias denotes the scalar lvalue, never a pointer-valued expression.
// The source variable must already be live in the enclosing lexical scope.
// Aliases cannot be reseated, stored as addresses or returned by reference.
func validateCPPLocalAlias(s Statement) error {
	switch s.CPPAlias {
	case "lvalue", "rvalue", "pointer":
	default:
		return fmt.Errorf("unknown C++ alias kind %q", s.CPPAlias)
	}
	if s.Op != "declare" || !nativeAggregateScalar(s.Type) || s.Value == nil ||
		s.Value.Op != "variable" || s.Value.Type != s.Type || len(s.Value.Arguments) != 0 {
		return fmt.Errorf("C++ alias requires a scalar declaration bound to a matching variable")
	}
	return nil
}

// Until proof facts and atomic storage identities follow aliases, keep them
// out of functions that depend on distinguishing the original binding.
func validateCPPAliasEffects(f Function, functions map[string]Function) error {
	if !statementsMatchKoichiro(f.Body, func(s Statement) bool { return s.CPPAlias != "" }) {
		return nil
	}
	invariant := f.hasParameterInvariants()
	atomic := false
	walkStatementExpressions(f.Body, func(e Expression) {
		if e.Op == "call" && functions[e.Target].hasParameterInvariants() {
			invariant = true
		}
		if atomicMethod(e.Op) != "" && !isSharedAtomic(e.Arguments[0].Type) || atomicCompareExchangeRef(e.Op) {
			atomic = true
		}
	})
	if invariant || atomic {
		return fmt.Errorf("KIR function %s: C++ local aliases cannot share a function with parameter invariants or scalar atomic storage", f.Name)
	}
	return nil
}

// Use the binding itself rather than a converted scalar read. An intermediate
// copy would give a const reference the wrong identity.
func emitCPPLocalAlias(s Statement, name, root string) (declaration, lvalue string) {
	typ := cppType(s.Type)
	if s.ReadOnly {
		typ = "const " + typ
	}
	switch s.CPPAlias {
	case "pointer":
		return typ + "* const " + name + " = &" + root + ";", "(*" + name + ")"
	case "rvalue":
		return typ + "&& " + name + " = static_cast<" + typ + "&&>(" + root + ");", name
	default:
		return typ + "& " + name + " = " + root + ";", name
	}
}
