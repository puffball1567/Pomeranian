package kir

import "fmt"

var cppBitCountOperations = map[string]string{
	"popcount":           "popcount",
	"countLeadingZeros":  "countl_zero",
	"countTrailingZeros": "countr_zero",
	"countLeadingOnes":   "countl_one",
	"countTrailingOnes":  "countr_one",
}

func validateBitCount(e Expression) error {
	return validateFunctionBitCount(Function{}, e)
}

func validateFunctionBitCount(function Function, e Expression) error {
	if _, ok := cppBitCountOperations[e.Operator]; !ok {
		return fmt.Errorf("unknown bit-count operator")
	}
	if e.Type != TypeI64 || len(e.Arguments) != 1 {
		return fmt.Errorf("bit-count requires one unsigned operand and int64 result")
	}
	switch e.Arguments[0].Type {
	case TypeU8, TypeU16, TypeU32, TypeU64:
	default:
		if !isNativeEnum(e.Arguments[0].Type) && typeParameterConstraint(function, e.Arguments[0].Type) != "unsignedInteger" {
			return fmt.Errorf("bit-count requires an unsigned integer or unsignedInteger parameter")
		}
	}
	if e.Name != "" || e.Target != "" || e.Value != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("bit-count cannot carry unrelated metadata")
	}
	return nil
}

func emitCPPBitCount(e Expression, args []string) string {
	operation := cppBitCountOperations[e.Operator]
	return "static_cast<std::int64_t>(std::" + operation + "(static_cast<" + cppType(e.Arguments[0].Type) + ">(" + args[0] + ")))"
}
