package kirbridge

import "github.com/puffball1567/pomeranian/kir"

// Constant len/cap and array-range normalization may remove the last source
// use of a local. Retain its initializer and writes, but mark its value used
// so generated Go and warning-clean C++ accept the unchanged computation.
func markUnusedLocals(body []kir.Statement) []kir.Statement {
	used := map[string]bool{}
	var expression func(kir.Expression)
	expression = func(e kir.Expression) {
		if e.Op == "variable" {
			used[e.Name] = true
		}
		for _, arg := range e.Arguments {
			expression(arg)
		}
	}
	var scan func([]kir.Statement)
	scan = func(statements []kir.Statement) {
		for _, s := range statements {
			if s.Op == "array-set" || s.Op == "array-update" || s.Op == "record-set" || s.Op == "value-set" || s.Op == "value-update" {
				used[s.Name] = true
			}
			for _, e := range []*kir.Expression{s.Value, s.Condition, s.Index} {
				if e != nil {
					expression(*e)
				}
			}
			for _, index := range s.Indices {
				expression(index)
			}
			for _, step := range s.Path {
				if step.Index != nil {
					expression(*step.Index)
				}
			}
			scan(s.Body)
			scan(s.Then)
			scan(s.Else)
			for _, c := range s.Cases {
				for _, e := range c.Values {
					expression(e)
				}
				scan(c.Body)
			}
		}
	}
	scan(body)
	var rewrite func([]kir.Statement) []kir.Statement
	rewrite = func(statements []kir.Statement) []kir.Statement {
		var result []kir.Statement
		for _, original := range statements {
			s := original
			s.Body, s.Then, s.Else = rewrite(s.Body), rewrite(s.Then), rewrite(s.Else)
			s.Cases = append([]kir.SwitchCase(nil), s.Cases...)
			for i := range s.Cases {
				s.Cases[i].Body = rewrite(s.Cases[i].Body)
			}
			result = append(result, s)
			if s.Op == "declare" && !used[s.Name] {
				e := kir.Expression{Op: "variable", Type: s.Type, Name: s.Name}
				result = append(result, kir.Statement{Op: "discard", Value: &e})
			}
		}
		return result
	}
	return rewrite(body)
}
