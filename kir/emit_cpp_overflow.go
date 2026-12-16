package kir

import "fmt"

func cppOverflowOperator(op string) string {
	switch op {
	case "checked-add", "saturating-add":
		return "+"
	case "checked-sub", "saturating-sub":
		return "-"
	case "checked-mul", "saturating-mul":
		return "*"
	}
	return ""
}

func moduleUsesOverflowArithmetic(m Module) bool {
	for _, f := range m.Functions {
		found := false
		walkStatementExpressions(f.Body, func(e Expression) {
			found = found || cppOverflowOperator(e.Op) != ""
		})
		if found {
			return true
		}
	}
	return false
}

// A single list-initialized argument sequences the two reads left to right.
// The aggregate holds copies, including when the right side mutates the left.
func emitCPPOverflow(e Expression, args []string) string {
	t := e.Arguments[0].Type
	return fmt.Sprintf("kir_overflow<%s, '%s', %s>({%s, %s})", cppType(e.Type),
		cppOverflowOperator(e.Op), cppType(t), cppIntegerArgument(t, args[0]), cppIntegerArgument(t, args[1]))
}

const cppOverflowPrelude = `
template <typename T>
struct kir_arithmetic_inputs { T left, right; };

template <typename R, char Op, typename T>
static inline R kir_overflow(kir_arithmetic_inputs<T> args) noexcept {
  T value{};
  bool overflow;
  if constexpr (Op == '+') overflow = __builtin_add_overflow(args.left, args.right, &value);
  else if constexpr (Op == '-') overflow = __builtin_sub_overflow(args.left, args.right, &value);
  else {
    static_assert(Op == '*');
    overflow = __builtin_mul_overflow(args.left, args.right, &value);
  }
  if constexpr (!std::is_same_v<R, T>) {
    return R{overflow, value};
  } else {
    if (!overflow) return value;
    if constexpr (std::is_unsigned_v<T>) {
      return Op == '-' ? T{} : kir_integer_max<T>;
    } else {
      const bool negative = Op == '*' ? (args.left < 0) != (args.right < 0) : args.left < 0;
      return negative ? kir_integer_lowest<T> : kir_integer_max<T>;
    }
  }
}
`
