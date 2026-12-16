package kir

import "fmt"

func validateBitShape(e Expression) error {
	return validateFunctionBitShape(Function{}, e)
}

func validateFunctionBitShape(function Function, e Expression) error {
	if e.Operator != "bitWidth" && e.Operator != "bitFloor" && e.Operator != "bitCeil" && e.Operator != "hasSingleBit" {
		return fmt.Errorf("unknown bit shape operator")
	}
	if len(e.Arguments) != 1 {
		return fmt.Errorf("bit shape requires one operand")
	}
	input := e.Arguments[0].Type
	if !isNativeEnum(input) && !satisfiesIntegerConstraint(function, input, "unsignedInteger") {
		return fmt.Errorf("bit shape requires an unsigned integer or unsignedInteger parameter")
	}
	if isNativeEnum(input) && e.Operator == "bitCeil" {
		return fmt.Errorf("native enum bit ceiling requires tryBitCeil for checked overflow")
	}
	want := input
	if e.Operator == "bitWidth" {
		want = TypeI64
	}
	if e.Operator == "hasSingleBit" {
		want = TypeBool
	}
	if e.Type != want {
		return fmt.Errorf("bit shape result type mismatch")
	}
	if e.Name != "" || e.Target != "" || e.Value != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("bit shape cannot carry unrelated metadata")
	}
	return nil
}

func emitCPPBitShape(e Expression, args []string) string {
	value := cppIntegerArgument(e.Arguments[0].Type, args[0])
	if e.Operator == "bitCeil" {
		return "kir_bit_ceil(" + value + ")"
	}
	operation := map[string]string{"bitWidth": "bit_width", "bitFloor": "bit_floor", "hasSingleBit": "has_single_bit"}[e.Operator]
	return "static_cast<" + cppType(e.Type) + ">(std::" + operation + "(" + value + "))"
}
