package kir

import "slices"

// Change only private direct-call C++ signatures after KIR validation. Public
// wrappers, function pointers and foreign contracts keep their declared ABI.
func cppBorrowReadOnlyRecords(m Module) Module {
	fixed := map[string]bool{m.Entry: true}
	for _, export := range m.Exports {
		fixed[export.Symbol] = true
	}
	for _, fn := range m.Functions {
		walkStatementExpressions(fn.Body, func(e Expression) {
			if e.Op != "call" && e.Target != "" {
				fixed[e.Target] = true
			}
		})
	}
	m.Functions = slices.Clone(m.Functions)
	for i := range m.Functions {
		fn := &m.Functions[i]
		if fixed[fn.Symbol] || fn.ExportC || fn.ForeignCPP != nil || len(fn.TypeParameters) > 0 ||
			fn.hasCPPAliasParameters() || fn.hasParameterInvariants() {
			continue
		}
		cloned := false
		for j, p := range fn.Parameters {
			if p.Ownership != OwnershipValue || !isRecord(p.Type) || isMoveOnly(p.Type) ||
				!cppHeapStorageValue(p.Type) || !cppReadOnlyRecordBody(fn.Body, p.Name) {
				continue
			}
			if !cloned {
				fn.Parameters = slices.Clone(fn.Parameters)
				cloned = true
			}
			fn.Parameters[j].Ownership = OwnershipBorrow
		}
	}
	return m
}

// Restrict borrowing to value-only bodies. Calls, address-taking, delayed
// work and writes to any subobject of the parameter need a separate proof.
func cppReadOnlyRecordBody(body []Statement, name string) bool {
	for _, s := range body {
		if s.Name == name || s.CPPAlias != "" || s.Op == "defer" {
			return false
		}
		// Keep by-value parameters that become fields of a returned aggregate.
		// The builder can move them. Borrowing here also makes a forwarding
		// caller appear to return storage belonging to its input.
		if s.Op == "return" && s.Value != nil && cppAggregateStoresParameter(*s.Value, name) {
			return false
		}
		ok := true
		walkStatementInputs(s, func(e Expression) {
			switch e.Op {
			case "constant", "variable", "record-field", "dynamic-read", "dynamic-len", "array-index", "array-len",
				"binary", "unary", "convert", "select", "record-new", "record-merge", "string-literal":
			default:
				ok = false
			}
		})
		if !ok {
			return false
		}
		for _, nested := range statementBodies(s) {
			if !cppReadOnlyRecordBody(nested, name) {
				return false
			}
		}
	}
	return true
}

func cppAggregateStoresParameter(e Expression, name string) bool {
	if e.Op != "record-new" && e.Op != "array-new" {
		return false
	}
	for _, arg := range e.Arguments {
		if (arg.Op == "variable" && arg.Name == name) || cppAggregateStoresParameter(arg, name) {
			return true
		}
	}
	return false
}

// Returning a single unchanged spread is an identity operation. Returning the
// local directly lets C++ elide it or move it after its last observation.
func cppReturnSpread(e Expression, f Function) Expression {
	if len(e.Arguments) == 1 && cppTerminalSpreadLocal(e, f) != "" {
		return e.Arguments[0]
	}
	return e
}

func cppTerminalSpreadLocal(e Expression, f Function) string {
	if e.Op != "record-merge" || len(e.Arguments) == 0 || isMoveOnly(e.Type) ||
		!cppHeapStorageValue(e.Type) {
		return ""
	}
	local := e.Arguments[0]
	if local.Op != "variable" || local.Type != e.Type {
		return ""
	}
	for _, p := range f.Parameters {
		if p.Name == local.Name {
			return ""
		}
	}
	if !cppCanElideSpread(f.Body) {
		return ""
	}
	return local.Name
}

func cppCanElideSpread(body []Statement) bool {
	for _, s := range body {
		if s.Op == "defer" || s.CPPAlias != "" {
			return false
		}
		for _, nested := range statementBodies(s) {
			if !cppCanElideSpread(nested) {
				return false
			}
		}
	}
	return true
}
