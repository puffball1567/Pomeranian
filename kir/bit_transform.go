package kir

import "fmt"

func validateBitTransform(e Expression) error {
	return validateFunctionBitTransform(Function{}, e)
}

func validateFunctionBitTransform(function Function, e Expression) error {
	rotation := e.Operator == "rotateLeft" || e.Operator == "rotateRight"
	if !rotation && e.Operator != "reverseBits" && e.Operator != "reverseBytes" {
		return fmt.Errorf("unknown bit transform")
	}
	arity := 1
	if rotation {
		arity = 2
	}
	if len(e.Arguments) != arity {
		return fmt.Errorf("bit transform argument count mismatch")
	}
	if !isNativeEnum(e.Type) && !satisfiesIntegerConstraint(function, e.Type, "unsignedInteger") {
		return fmt.Errorf("bit transform requires unsigned integer or unsignedInteger result")
	}
	if e.Arguments[0].Type != e.Type {
		return fmt.Errorf("bit transform operand/result width mismatch")
	}
	if rotation && !satisfiesIntegerConstraint(function, e.Arguments[1].Type, "integer") {
		return fmt.Errorf("rotation count requires a fixed-width integer")
	}
	if e.Name != "" || e.Target != "" || e.Value != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("bit transform cannot carry unrelated metadata")
	}
	return nil
}

func emitCPPBitTransform(e Expression, args []string) string {
	t := cppType(e.Type)
	if e.Operator == "reverseBits" || e.Operator == "reverseBytes" {
		value := "static_cast<" + t + ">(" + args[0] + ")"
		if e.Operator == "reverseBytes" && e.Type == TypeU8 {
			return value
		}
		return cppReversalName(e.Type, e.Operator == "reverseBits") + "(" + value + ")"
	}
	op := "std::rotl"
	if e.Operator == "rotateRight" {
		op = "std::rotr"
	}
	// Reduce before converting the count to int. This also handles the
	// minimum signed count without negating it.
	rotate := func(value, count string) string {
		return op + "(static_cast<" + t + ">(" + value + "), static_cast<int>((" + count + ") % std::numeric_limits<" + t + ">::digits))"
	}
	if cppStableIntegerOperand(e.Arguments[0]) && cppStableIntegerOperand(e.Arguments[1]) {
		return rotate(args[0], args[1])
	}
	// A count expression can mutate the source of the first argument.
	return "([&]() noexcept -> " + t + " { const auto kir_bits_value = " + args[0] +
		"; const auto kir_bits_count = " + args[1] + "; return " + rotate("kir_bits_value", "kir_bits_count") + "; }())"
}
