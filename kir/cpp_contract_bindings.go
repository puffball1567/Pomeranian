package kir

type cppContractProof struct {
	writes         map[string]bool
	equalityGuards bool
}

func cppFunctionContractProof(function Function, functions map[string]Function) cppContractProof {
	checked := function.hasParameterInvariants()
	var proof cppContractProof
	var atomicWrites []string
	walkStatementExpressions(function.Body, func(e Expression) {
		if e.Op == "call" {
			callee := functions[e.Target]
			checked = checked || callee.hasParameterInvariants()
			proof.equalityGuards = proof.equalityGuards || hasEqualParameters(callee)
		}
		if e.Op != "atomic-load" && e.Op != "atomic-is-lock-free" && atomicMethod(e.Op) != "" && len(e.Arguments) != 0 && e.Arguments[0].Op == "variable" && isRuntimeInteger(e.Arguments[0].Type) {
			atomicWrites = append(atomicWrites, e.Arguments[0].Name)
		}
		if atomicCompareExchangeRef(e.Op) && len(e.Arguments) == 3 && isRuntimeInteger(e.Arguments[1].Type) {
			atomicWrites = append(atomicWrites, e.Arguments[1].Name)
		}
	})
	if checked {
		proof.writes = make(map[string]bool)
		recordIntegerWrites(function.Body, proof.writes)
		for _, storage := range atomicWrites {
			proof.writes[storage] = true
		}
	}
	return proof
}

func recordIntegerWrites(body []Statement, writes map[string]bool) {
	for _, s := range body {
		if s.Op == "assign" && isRuntimeInteger(s.Type) {
			writes[s.Name] = true
		}
		for _, nested := range statementBodies(s) {
			recordIntegerWrites(nested, writes)
		}
	}
}

// The C++ identity conversion preserves the integer value and gives Koichiro
// a fresh read without bounds inferred before an assignment.
func cppContractRead(symbol string, typ Type, written bool) string {
	if written && isRuntimeInteger(typ) {
		return "kir_cast<" + cppType(typ) + ">(" + symbol + ")"
	}
	return symbol
}

func cppContractReads(bindings map[string]string, types map[string]Type, writes map[string]bool) map[string]string {
	if len(writes) == 0 {
		return bindings
	}
	reads := copyNames(bindings)
	for name := range writes {
		if symbol, ok := bindings[name]; ok {
			reads[name] = cppContractRead(symbol, types[name], true)
		}
	}
	return reads
}
