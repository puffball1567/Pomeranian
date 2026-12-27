package kir

// A C entry can own the implementation when its C and C++ signatures use the
// same types and no KIR caller depends on a private, non-interposable symbol.
// Struct signatures need a wrapper that converts between the C declaration
// and the private native struct. Keep internal calls, function pointers and
// declared callback targets private.
func directLibraryCExports(module Module) map[string]string {
	direct := make(map[string]string)
	for _, f := range module.Functions {
		if !f.ExportC || cABIUsesRecord(f) {
			continue
		}
		direct[f.Symbol] = f.ExportSymbol
	}
	if len(direct) == 0 {
		return direct
	}
	var retainPrivate func([]Statement)
	retainPrivate = func(body []Statement) {
		for _, s := range body {
			if len(direct) == 0 {
				return
			}
			for _, target := range s.KoichiroCalls {
				delete(direct, target)
			}
			walkStatementInputs(s, func(e Expression) {
				if e.Target != "" {
					delete(direct, e.Target)
				}
			})
			for _, nested := range statementBodies(s) {
				retainPrivate(nested)
			}
		}
	}
	for _, f := range module.Functions {
		retainPrivate(f.Body)
	}
	return direct
}
