package kir

import "fmt"

// A local alias denotes the original lvalue, never a pointer-valued expression.
// The storage is a live variable or a temporary bound for this lexical scope.
// Aliases cannot be reseated, stored as addresses or returned by reference.
func validateCPPLocalAlias(s Statement) error {
	switch s.CPPAlias {
	case cppScalarNew:
		if s.Op != "declare" || !nativeAggregateScalar(s.Type) || s.ReadOnly || s.Value == nil || s.Value.Type != s.Type {
			return fmt.Errorf("new requires a matching initialized scalar pointer")
		}
		return nil
	case "c-array-ref", "c-array-pointer", "c-array-rvalue":
		if _, _, ok := NativeStructArrayShape(s.Type); !ok {
			return fmt.Errorf("C array alias requires a nonempty native array shape")
		}
	case "lvalue", "rvalue", "pointer":
	default:
		return fmt.Errorf("unknown C++ alias kind %q", s.CPPAlias)
	}
	if s.Op != "declare" || !cppAliasType(s.Type) || s.Value == nil || s.Value.Type != s.Type {
		return fmt.Errorf("C++ alias requires matching scalar, native struct or fixed array storage")
	}
	if _, ok := cppAliasRoot(*s.Value); !ok && cppLocalTemporaryRoot(s) == nil {
		return fmt.Errorf("C++ alias requires named storage or a compatible lifetime-extended temporary")
	}
	return nil
}

// Until proof facts and atomic storage identities follow aliases, keep them
// out of functions that depend on distinguishing the original binding.
func validateCPPAliasEffects(f Function, functions map[string]Function) error {
	hasAliases := f.hasCPPAliasParameters() || statementsMatchKoichiro(f.Body, func(s Statement) bool { return s.CPPAlias != "" })
	invariant := f.hasParameterInvariants()
	atomic := false
	walkStatementExpressions(f.Body, func(e Expression) {
		if e.Op == "native-struct-array-ref" || e.Op == "call" && functions[e.Target].hasCPPAliasParameters() {
			hasAliases = true
		}
		if e.Op == "call" && functions[e.Target].hasParameterInvariants() {
			invariant = true
		}
		if atomicMethod(e.Op) != "" && !isSharedAtomic(e.Arguments[0].Type) || atomicCompareExchangeRef(e.Op) {
			atomic = true
		}
	})
	if hasAliases && (invariant || atomic) {
		return fmt.Errorf("KIR function %s: C++ local aliases cannot share a function with parameter invariants or scalar atomic storage", f.Name)
	}
	if hasAliases {
		return validateCArrayBindings(f, functions)
	}
	return nil
}

// Use the binding itself rather than a converted read. An intermediate
// copy would give a const reference the wrong identity.
func emitCPPLocalAlias(s Statement, name, root string) (declaration, lvalue string) {
	typ := cppAliasObjectType(s.Type, s.CPPAlias)
	if s.ReadOnly {
		typ = "const " + typ
	}
	switch s.CPPAlias {
	case "pointer", "c-array-pointer":
		return typ + "* const " + name + " = &" + root + ";", "(*" + name + ")"
	case "rvalue", "c-array-rvalue":
		if cppLocalTemporaryRoot(s) == s.Value && s.Value != nil {
			return typ + "&& " + name + " = " + root + ";", name
		}
		return typ + "&& " + name + " = static_cast<" + typ + "&&>(" + root + ");", name
	default:
		return typ + "& " + name + " = " + root + ";", name
	}
}
