package kir

import "fmt"

func validateSaturatingArithmetic(e Expression) error {
	return validateFunctionSaturatingArithmetic(Function{}, e)
}

func validateFunctionSaturatingArithmetic(function Function, e Expression) error {
	integer := isRuntimeInteger(e.Type) || integerParameterConstraint(typeParameterConstraint(function, e.Type))
	if !integer || len(e.Arguments) != 2 || e.Arguments[0].Type != e.Type || e.Arguments[1].Type != e.Type {
		return fmt.Errorf("saturating arithmetic requires two matching integer operands and result")
	}
	if e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("saturating arithmetic carries unrelated metadata")
	}
	return nil
}
