package kir

import (
	"fmt"
	"maps"
)

// KIR shares shape descriptors between std::array values and inline C arrays.
// Track which storage an lvalue denotes until the last subscript. No implicit
// array-to-pointer conversion or conversion between representations is valid.
type cArrayScope map[string]bool

func (scope cArrayScope) raw(e Expression) bool {
	if !isArray(e.Type) {
		return false
	}
	for e.Op == "array-index" {
		e = e.Arguments[0]
	}
	return e.Op == "native-struct-array-ref" || e.Op == "variable" && scope[e.Name]
}

func validateCArrayBindings(f Function, functions map[string]Function) error {
	params := cArrayScope{}
	for _, p := range f.Parameters {
		if cArrayMode(p.CPPAlias) {
			params[p.Name] = true
		}
	}

	var check func(Expression, cArrayScope, bool) error
	check = func(e Expression, scope cArrayScope, wantRaw bool) error {
		if scope.raw(e) != wantRaw {
			return fmt.Errorf("KIR function %s: C array storage requires a matching C array reference or pointer", f.Name)
		}
		for i, arg := range e.Arguments {
			raw := false
			if e.Op == "call" {
				raw = cArrayMode(functions[e.Target].Parameters[i].CPPAlias)
			}
			if i == 0 && (e.Op == "array-index" || e.Op == "array-len") && arg.Op != "native-struct-array-ref" {
				raw = scope.raw(arg)
			}
			if err := check(arg, scope, raw); err != nil {
				return err
			}
		}
		return nil
	}
	var block func([]Statement, cArrayScope) error
	block = func(body []Statement, scope cArrayScope) error {
		for _, s := range body {
			if scope[s.Name] && (s.Op == "assign" || s.Op == "value-set" || s.Op == "value-update" ||
				(s.Op == "array-set" || s.Op == "array-update") && isArray(arrayWriteElement(s))) {
				return fmt.Errorf("KIR function %s: C arrays cannot be assigned as a whole", f.Name)
			}
			alias := cArrayMode(s.CPPAlias)
			if s.Value != nil {
				if err := check(*s.Value, scope, alias); err != nil {
					return err
				}
			}
			if s.Condition != nil {
				if err := check(*s.Condition, scope, false); err != nil {
					return err
				}
			}
			for _, index := range statementIndices(s) {
				if err := check(index, scope, false); err != nil {
					return err
				}
			}
			for _, c := range s.Cases {
				for _, v := range c.Values {
					if err := check(v, scope, false); err != nil {
						return err
					}
				}
			}
			if alias {
				scope[s.Name] = true
			}
			for _, nested := range statementBodies(s) {
				if len(nested) > 0 {
					if err := block(nested, maps.Clone(scope)); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}
	return block(f.Body, params)
}
