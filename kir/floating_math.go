package kir

import "fmt"

var cppFloatingMath = map[string]string{
	"abs": "fabs", "floor": "floor", "ceil": "ceil", "trunc": "trunc", "round": "round",
	"sqrt": "sqrt", "cbrt": "cbrt",
	"sin": "sin", "cos": "cos", "tan": "tan", "asin": "asin", "acos": "acos", "atan": "atan",
	"sinh": "sinh", "cosh": "cosh", "tanh": "tanh", "asinh": "asinh", "acosh": "acosh", "atanh": "atanh",
	"exp": "exp", "exp2": "exp2", "expm1": "expm1", "log": "log", "log2": "log2", "log10": "log10", "log1p": "log1p",
}

func validateFloatingMath(e Expression) error {
	return validateFunctionFloatingMath(Function{}, e)
}

func validateFunctionFloatingMath(function Function, e Expression) error {
	if cppFloatingMath[e.Operator] == "" || !satisfiesTypeParameterConstraint(function, e.Type, "floating") || len(e.Arguments) != 1 || e.Arguments[0].Type != e.Type || e.Name != "" || e.Target != "" || e.Value != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("floating math requires a known operation and one matching float32/float64 operand without unrelated metadata")
	}
	return nil
}

func emitCPPFloatingMath(e Expression, argument string) string {
	return "std::" + cppFloatingMath[e.Operator] + "(" + argument + ")"
}

const cppFloatingMinMaxPrelude = `
#include <cmath>
template <bool Minimum, typename T> static inline T kir_float_extremum(T left, T right) noexcept {
  if constexpr (std::is_floating_point_v<T>) {
    if (std::isnan(left) || std::isnan(right)) return std::numeric_limits<T>::quiet_NaN();
    if (left == right) {
      if (left == T{0}) {
        const bool negative = Minimum ? (std::signbit(left) || std::signbit(right))
                                      : (std::signbit(left) && std::signbit(right));
        return negative ? -T{0} : T{0};
      }
      return left;
    }
  }
  return (Minimum ? left < right : left > right) ? left : right;
}

`
