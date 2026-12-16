package kir

import "fmt"

func checkedArithmeticType(t Type) Type {
	return RecordType([]RecordField{{Name: "overflow", Type: TypeBool}, {Name: "value", Type: t}})
}

func validateCheckedArithmetic(e Expression) error {
	return validateFunctionCheckedArithmetic(Function{}, e)
}

func validateFunctionCheckedArithmetic(function Function, e Expression) error {
	if len(e.Arguments) != 2 {
		return fmt.Errorf("checked arithmetic requires two operands")
	}
	t := e.Arguments[0].Type
	integer := isRuntimeInteger(t) || integerParameterConstraint(typeParameterConstraint(function, t))
	if !integer || e.Arguments[1].Type != t || e.Type != checkedArithmeticType(t) {
		return fmt.Errorf("checked arithmetic operand/result type mismatch")
	}
	if e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("checked arithmetic carries unrelated metadata")
	}
	return nil
}
