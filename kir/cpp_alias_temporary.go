package kir

// Only expressions that produce independent values can materialize new
// storage. In particular a selection can still designate an existing object.
func cppAliasPrvalue(e Expression) bool {
	switch e.Op {
	case "constant", "binary", "unary", "convert", "call", "native-struct-new", "array-new":
		return true
	}
	return false
}

// A local reference can extend an entire temporary, including the enclosing
// struct of a member. Built-in subscripting preserves that relationship.
// Calls to std::array::operator[] do not.
func cppLocalTemporaryRoot(s Statement) *Expression {
	switch s.CPPAlias {
	case "lvalue", "c-array-ref":
		if !s.ReadOnly {
			return nil
		}
	case "rvalue", "c-array-rvalue":
	default:
		return nil
	}
	return cppAliasTemporaryRoot(s.Value, s.Type, s.CPPAlias)
}

// A member can be bound only through built-in projections of a temporary
// struct. Preserve the distinction between inline C arrays and value arrays.
func cppAliasTemporaryRoot(e *Expression, typ Type, mode string) *Expression {
	if e == nil || e.Type != typ || cArrayMode(mode) != (e.Op == "native-struct-array-ref") {
		return nil
	}
	if cppAliasPrvalue(*e) {
		return e
	}
	for e.Op == "native-struct-read" || e.Op == "native-struct-array-read" || e.Op == "native-struct-array-ref" {
		if len(e.Arguments) == 0 {
			return nil
		}
		e = &e.Arguments[0]
	}
	if isNativeStruct(e.Type) && (e.Op == "call" || e.Op == "native-struct-new") {
		return e
	}
	return nil
}

// A scalar literal may have a different C++ width from its KIR type.
// Materialize the exact width before binding either a local or an argument.
func emitCPPAliasTemporary(e Expression, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	value, err := emitCPPExpressionWithEffects(e, bindings, functions, effects)
	if err != nil || isNativeStruct(e.Type) || isArray(e.Type) {
		return value, err
	}
	return "static_cast<" + cppType(e.Type) + ">(" + value + ")", nil
}

// Copy only the selector spine. Other analyses may still hold the input KIR.
func cppTemporaryProjection(e *Expression, root *Expression, key string) Expression {
	if e == root {
		return Expression{Op: "variable", Name: key, Type: root.Type}
	}
	result := *e
	result.Arguments = append([]Expression(nil), e.Arguments...)
	result.Arguments[0] = cppTemporaryProjection(&e.Arguments[0], root, key)
	return result
}

func emitCPPLocalStorage(s Statement, name, padding string, bindings map[string]string, functions map[string]Function, effects map[string]bool) (prefix, storage string, err error) {
	return emitCPPBoundStorage(s.Value, cppLocalTemporaryRoot(s), s.ReadOnly, name, padding, bindings, functions, effects)
}

func emitCPPBoundStorage(e, root *Expression, readOnly bool, name, padding string, bindings map[string]string, functions map[string]Function, effects map[string]bool) (prefix, storage string, err error) {
	if root == nil {
		storage, err = emitCPPAliasStorage(*e, bindings, functions, effects)
		return
	}
	value, err := emitCPPAliasTemporary(*root, bindings, functions, effects)
	if err != nil || root == e {
		return "", value, err
	}

	// A bounds-checking helper returning a reference cannot extend its input's
	// lifetime. Materialize the complete struct in the enclosing block or call
	// before selecting the member. The initializer is evaluated exactly once.
	owner := "kir_lifetime_" + name
	qualifier := ""
	if readOnly {
		qualifier = "const "
	}
	prefix = padding + qualifier + "auto " + owner + " = " + value + ";\n"
	local := copyNames(bindings)
	key := "@" + owner
	local[key] = owner
	path := cppTemporaryProjection(e, root, key)
	storage, err = emitCPPAliasStorage(path, local, functions, effects)
	return
}
