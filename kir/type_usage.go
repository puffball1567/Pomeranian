package kir

// Value-type queries include signatures, otherwise-unused declarations and
// type arguments, so a backend profile cannot be bypassed with dead values.
func typeUses(t Type, predicate func(Type) bool) bool {
	var visit func(Type) bool
	visit = func(t Type) bool { return visitType(t, predicate, visit) }
	return visit(t)
}

func visitType(t Type, predicate, visit func(Type) bool) bool {
	if predicate(t) {
		return true
	}
	if args, specialized := NativeObjectTemplateInfo(t); specialized {
		for _, arg := range args {
			if arg.Kind == "type" && visit(arg.Type) {
				return true
			}
		}
	}
	// A signature or unused null handle must retain its payload's backend
	// profile, including IEEE and fast-math guards for floating storage.
	for _, element := range []func(Type) (Type, bool){ownedScalarElement, boundedBoxElement, scalarRefElement, sharedBoxElement, weakBoxElement, taskElement, channelElement} {
		if payload, ok := element(t); ok {
			return visit(payload)
		}
	}
	if k, v, ok := MapInfo(t); ok {
		return visit(k) || visit(v)
	}
	if element, ok := DynamicArrayInfo(t); ok {
		return visit(element)
	}
	if _, element, ok := arrayDescriptor(t); ok {
		return visit(element)
	}
	if fields, ok := recordFields(t); ok {
		for _, field := range fields {
			if visit(field.Type) {
				return true
			}
		}
	}
	if fields, ok := NativeStructFields(t); ok {
		for _, field := range fields {
			if visit(field.Type) {
				return true
			}
		}
	}
	if fields, ok := NativeUnionFields(t); ok {
		for _, field := range fields {
			if visit(field.Type) {
				return true
			}
		}
	}
	if parameters, result, ok := FunctionInfo(t); ok {
		if visit(result) {
			return true
		}
		for _, parameter := range parameters {
			if visit(parameter) {
				return true
			}
		}
	}
	return false
}

func moduleUsesType(m Module, predicate func(Type) bool) bool {
	found := false
	// A module can contain thousands of references to the same nested type.
	// Query each shape at most once per predicate, including types reached
	// through a field. Collecting predicates see each distinct type once.
	seen := map[Type]bool{}
	var visit func(Type) bool
	visit = func(t Type) bool {
		if seen[t] {
			return false
		}
		seen[t] = true
		return visitType(t, predicate, visit)
	}
	check := func(t Type) { found = found || visit(t) }
	var declarations func([]Statement)
	declarations = func(body []Statement) {
		for _, s := range body {
			check(s.Type)
			for _, nested := range statementBodies(s) {
				declarations(nested)
			}
		}
	}
	for _, f := range m.Functions {
		check(f.Result)
		for _, p := range f.Parameters {
			check(p.Type)
		}
		declarations(f.Body)
		walkStatementExpressions(f.Body, func(e Expression) {
			check(e.Type)
			for _, t := range e.TypeArguments {
				check(t)
			}
		})
	}
	return found
}
