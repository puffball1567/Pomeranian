package kir

// A C entry can own the implementation when the signature needs no bool/byte
// adaptation and no KIR caller depends on a private, non-interposable symbol.
// Keep internal calls, function pointers and declared callback targets private.
func directLibraryCExports(module Module) map[string]string {
	direct := make(map[string]string)
	for _, f := range module.Functions {
		if !f.ExportC || f.Result == TypeBool {
			continue
		}
		direct[f.Symbol] = f.ExportSymbol
		for _, p := range f.Parameters {
			if p.Type == TypeBool {
				delete(direct, f.Symbol)
				break
			}
		}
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
