package kir

import "fmt"

func validateFloatingInteger(e Expression) error {
	return validateFunctionFloatingInteger(Function{}, e)
}

func validateFunctionFloatingInteger(function Function, e Expression) error {
	if len(e.Arguments) != 1 || e.Value != "" || e.Name != "" || e.Target != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("floating integer conversion requires one operand without unrelated metadata")
	}
	fields, ok := RecordInfo(e.Type)
	if !ok || len(fields) != 2 || fields[0].Name != "ok" || fields[0].Type != TypeBool || fields[1].Name != "value" || !satisfiesIntegerConstraint(function, fields[1].Type, "integer") || !satisfiesTypeParameterConstraint(function, e.Arguments[0].Type, "floating") {
		return fmt.Errorf("floating integer conversion requires a floating operand and {ok:bool,value:integer} result with sufficient constraints")
	}
	return nil
}

func emitCPPFloatingInteger(e Expression, argument string) string {
	fields, _ := RecordInfo(e.Type)
	return fmt.Sprintf("kir_try_integer<%s, %s>(%s)", cppType(e.Type), cppType(fields[1].Type), argument)
}

const cppFloatingIntegerPrelude = `
template <typename R, typename To, typename From> static inline R kir_try_integer(From value) noexcept {
  if (!std::isfinite(value)) return R{false, To{}};
  const From truncated = std::trunc(value);
  // Exclusive powers of two are exact in both IEEE widths. Converting the
  // integer maximum to floating point instead can round upward (i64/u64).
  constexpr auto digits = std::numeric_limits<To>::digits;
  constexpr From upper = static_cast<From>(std::uint64_t{1} << (digits - 1)) * From{2};
  constexpr From lower = std::numeric_limits<To>::is_signed ? -upper : From{0};
  if (!(truncated >= lower && truncated < upper)) return R{false, To{}};
  return R{true, static_cast<To>(truncated)};
}

// C++ floating-integral conversion truncates toward zero. A NaN or a value
// whose truncation does not fit the destination is undefined in C++
// ([conv.fpint]/1); the conversion traps instead of invoking it.
template <typename To, typename From> static inline To kir_float_integer(From value) noexcept {
  const From truncated = std::trunc(value);
  constexpr auto digits = std::numeric_limits<To>::digits;
  constexpr From upper = static_cast<From>(std::uint64_t{1} << (digits - 1)) * From{2};
  constexpr From lower = std::numeric_limits<To>::is_signed ? -upper : From{0};
  if (!(truncated >= lower && truncated < upper)) kir_trap();
  return static_cast<To>(truncated);
}

`
