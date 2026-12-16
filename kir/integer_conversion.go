package kir

import "fmt"

func integerConversionOperation(op string) bool {
	return op == "integer-convert-checked" || op == "integer-convert-saturating"
}

func validateIntegerConversion(f Function, e Expression) error {
	if !integerConversionOperation(e.Op) || len(e.Arguments) != 1 || e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("integer conversion arity or metadata mismatch")
	}
	target := e.Type
	if e.Op == "integer-convert-checked" {
		fields, ok := RecordInfo(e.Type)
		if !ok || len(fields) != 2 || fields[0].Name != "ok" || fields[0].Type != TypeBool || fields[1].Name != "value" {
			return fmt.Errorf("checked integer conversion requires an exact success/value record")
		}
		target = fields[1].Type
	}
	if !satisfiesIntegerConstraint(f, target, "integer") || !satisfiesIntegerConstraint(f, e.Arguments[0].Type, "integer") {
		return fmt.Errorf("integer conversion requires integer source and target constraints")
	}
	return nil
}

func moduleUsesIntegerConversion(m Module) bool {
	found := false
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) { found = found || integerConversionOperation(e.Op) })
	}
	return found
}

func emitCPPIntegerConversion(e Expression, argument string) string {
	target := e.Type
	if e.Op == "integer-convert-checked" {
		fields, _ := RecordInfo(e.Type)
		target = fields[1].Type
	}
	callee := fmt.Sprintf("kir_integer_conversion<%s, %s, %t>", cppType(e.Type), cppType(target), e.Op == "integer-convert-saturating")
	return callee + "(" + cppIntegerArgument(e.Arguments[0].Type, argument) + ")"
}

const cppIntegerConversionPrelude = `
template <typename R, typename To, bool Saturating, typename From>
static inline R kir_integer_conversion(From value) noexcept {
  if constexpr (Saturating) {
    if (std::in_range<To>(value)) return static_cast<To>(value);
    return std::cmp_less(value, std::numeric_limits<To>::min()) ?
        std::numeric_limits<To>::min() : std::numeric_limits<To>::max();
  } else {
    R result{};
    if (std::in_range<To>(value)) {
      result.F0 = true;
      result.F1 = static_cast<To>(value);
    }
    return result;
  }
}
`
