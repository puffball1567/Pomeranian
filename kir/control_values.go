package kir

import "fmt"

// Control-specific admission shares a complete structural value walk. Generic
// type arguments still require a separate copyability proof.
func validateControlValues(function Function, statement Statement, valueType func(Function, Type) bool, control string) error {
	boundary := "ownership backedges"
	if control == "switch" {
		boundary = "ownership joins"
	}
	var expression func(Expression) error
	expression = func(e Expression) error {
		if !valueType(function, e.Type) {
			return fmt.Errorf("%s value type %s requires unsupported %s", control, e.Type, boundary)
		}
		for _, typ := range e.TypeArguments {
			if !scalarLoopValueType(function, typ) {
				return fmt.Errorf("%s type arguments require a copyability proof", control)
			}
		}
		for _, arg := range e.Arguments {
			if err := expression(arg); err != nil {
				return err
			}
		}
		return nil
	}
	var statements func([]Statement) error
	statements = func(body []Statement) error {
		for _, s := range body {
			if !valueType(function, s.Type) {
				return fmt.Errorf("%s binding type %s requires unsupported %s", control, s.Type, boundary)
			}
			if s.Value != nil {
				if err := expression(*s.Value); err != nil {
					return err
				}
			}
			if s.Condition != nil {
				if err := expression(*s.Condition); err != nil {
					return err
				}
			}
			for _, index := range statementIndices(s) {
				if err := expression(index); err != nil {
					return err
				}
			}
			for _, c := range s.Cases {
				for _, value := range c.Values {
					if err := expression(value); err != nil {
						return err
					}
				}
			}
			for _, nested := range statementBodies(s) {
				if err := statements(nested); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return statements([]Statement{statement})
}

func borrowedControlValueType(f Function, typ Type) bool {
	// Task handles copy a shared future. Replacing one binding never consumes
	// another, even across a case exit or a loop backedge. Keep them outside
	// the structural copy proof used for containers and generic arguments.
	return isTask(typ) || isSharedHandle(typ) || isSharedAtomic(typ) ||
		isOwnedArray(typ) || isOwnedScalar(typ) || isOwnedRecord(typ) ||
		isBoundedBox(typ) || isNativeObject(typ) || isScalarRef(typ) || scalarLoopValueType(f, typ)
}
