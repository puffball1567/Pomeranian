package kir

// Only propagate the contract through known direct calls. Mark the active
// path unproven so a recursive cycle cannot justify its own contract.
func cppFixedStorageAnalysis(functions map[string]Function) func(string) bool {
	known := map[string]bool{}
	var preserves func(string) bool
	preserves = func(symbol string) bool {
		if result, ok := known[symbol]; ok {
			return result
		}
		known[symbol] = false
		known[symbol] = cppPreservesFixedStorage(functions[symbol], preserves)
		return known[symbol]
	}
	return preserves
}

// A fixed array's elements stay at the same addresses across value assignment.
// Declare that property only for plain operations on fixed storage. Koichiro
// checks the emitted contract against the body and the array access helpers.
func cppPreservesFixedStorage(f Function, calleePreserves func(string) bool) bool {
	fixed := false
	for _, p := range f.Parameters {
		if p.CPPAlias != "" && isArray(p.Type) {
			fixed = true
		}
	}
	if !fixed || f.ForeignCPP != nil || len(f.ReferenceEffects) != 0 {
		return false
	}
	if statementsMatchKoichiro(f.Body, func(s Statement) bool {
		switch s.Op {
		case "declare", "assign", "array-set", "array-update", "return", "if", "block", "discard":
			return s.Type != "" && !cppAliasType(s.Type)
		}
		return true
	}) {
		return false
	}
	preserves := true
	walkStatementExpressions(f.Body, func(e Expression) {
		switch e.Op {
		case "call":
			if !calleePreserves(e.Target) {
				preserves = false
			}
		case "native-struct-write", "native-struct-array-write":
			// Only plain native members are assignable through a fixed array.
		case "constant", "variable", "binary", "unary", "convert",
			"array-new", "array-index", "array-len", "native-struct-new", "native-struct-read", "native-struct-array-read", "native-struct-array-ref":
			if e.Type != TypeConstInt && e.Type != TypeConstBool && !cppAliasType(e.Type) {
				preserves = false
			}
		default:
			// Other operations may affect storage outside the fixed arrays.
			preserves = false
		}
	})
	return preserves
}
