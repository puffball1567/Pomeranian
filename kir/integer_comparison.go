package kir

import "fmt"

var integerComparisons = map[string]string{
	"cmpEqual": "cmp_equal", "cmpNotEqual": "cmp_not_equal",
	"cmpLess": "cmp_less", "cmpLessEqual": "cmp_less_equal",
	"cmpGreater": "cmp_greater", "cmpGreaterEqual": "cmp_greater_equal",
}

func validateIntegerComparison(f Function, e Expression) error {
	if e.Type != TypeBool || e.Name != "" || e.Target != "" || e.Value != "" || e.Intrinsic != "" || len(e.Fields) != 0 {
		return fmt.Errorf("integer predicate requires a boolean result and no unrelated metadata")
	}
	switch e.Op {
	case "integer-in-range":
		if e.Operator != "" || len(e.Arguments) != 1 || len(e.TypeArguments) != 1 || !satisfiesIntegerConstraint(f, e.TypeArguments[0], "integer") {
			return fmt.Errorf("integer-in-range requires one integer target and one operand")
		}
	case "integer-compare":
		if integerComparisons[e.Operator] == "" || len(e.Arguments) != 2 || len(e.TypeArguments) != 0 {
			return fmt.Errorf("integer-compare requires a comparison operator and two operands")
		}
	default:
		return fmt.Errorf("unknown integer predicate")
	}
	for _, arg := range e.Arguments {
		if !satisfiesIntegerConstraint(f, arg.Type, "integer") {
			return fmt.Errorf("integer predicate requires integer operands")
		}
	}
	return nil
}

func emitCPPIntegerComparison(e Expression, args []string) string {
	left := cppType(e.Arguments[0].Type)
	if e.Op == "integer-in-range" {
		return fmt.Sprintf("std::in_range<%s>(static_cast<%s>(%s))", cppType(e.TypeArguments[0]), left, args[0])
	}
	return cppIntegerCall(e, args, "std::"+integerComparisons[e.Operator])
}
