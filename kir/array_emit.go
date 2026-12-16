package kir

import (
	"fmt"
	"strings"
)

func emitGoArray(e Expression, arguments []string) string {
	switch e.Op {
	case "array-new":
		_, element, _ := ArrayInfo(e.Type)
		values := append([]string(nil), arguments...)
		for i := range values {
			values[i] = goCoerce(element, e.Arguments[i].Type, values[i])
		}
		return goType(e.Type) + "{" + strings.Join(values, ", ") + "}"
	case "array-index":
		return "(" + arguments[0] + ")[" + arguments[1] + "]"
	case "array-len":
		length, _, _ := ArrayInfo(e.Arguments[0].Type)
		// This IR operation evaluates its operand. The source adapter folds
		// unevaluated constant len/cap before emitting this operation.
		return fmt.Sprintf("(func() int64 { _ = %s; return %d }())", arguments[0], length)
	}
	panic("validated array operation expected")
}

func emitCPPArray(e Expression, arguments []string) string {
	switch e.Op {
	case "array-new":
		if hasTemporaryBoundedOwner(e) {
			return emitCPPBoundedObservationArray(e, arguments)
		}
		_, element, _ := ArrayInfo(e.Type)
		values := append([]string(nil), arguments...)
		for i := range values {
			values[i] = cppCoerce(element, e.Arguments[i].Type, values[i])
		}
		return cppType(e.Type) + "{{" + strings.Join(values, ", ") + "}}"
	case "array-index":
		// The literal is in range and has no effects. The cast copies the
		// element before a temporary receiver reaches its end of lifetime.
		if e.Arguments[1].Op == "constant" && cppScalarLocalValue(e.Type) {
			return "static_cast<" + cppType(e.Type) + ">((" + arguments[0] + ")[" + arguments[1] + "])"
		}
		// Two named operands need no lifetime extension or sequencing.
		// Read by value so the element reference cannot escape.
		if e.Arguments[0].Op == "variable" && e.Arguments[1].Op == "variable" && cppScalarLocalValue(e.Type) {
			return "static_cast<" + cppType(e.Type) + ">(kir_array_at(" + arguments[0] + ", " + arguments[1] + "))"
		}
		// Preserve an lvalue array reference and extend an rvalue's lifetime
		// only through the checked read. Return a copy of the selected value.
		return "([&]() noexcept -> " + cppType(e.Type) + " { auto&& kir_array = " + arguments[0] + "; auto kir_index = " + arguments[1] + "; return kir_array_at(kir_array, kir_index); }())"
	case "array-len":
		length, _, _ := ArrayInfo(e.Arguments[0].Type)
		return fmt.Sprintf("(static_cast<void>(%s), std::int64_t{%d})", arguments[0], length)
	}
	panic("validated array operation expected")
}

func emitCPPArraySet(s Statement, bindings map[string]string, functions map[string]Function, effects map[string]bool, padding string) (string, error) {
	staging, target, err := emitCPPArrayAddress(s, bindings, functions, effects, padding)
	if err != nil {
		return "", err
	}
	value, err := emitCPPExpressionWithEffects(*s.Value, bindings, functions, effects)
	if err != nil {
		return "", err
	}
	element := arrayWriteElement(s)
	rhs := padding + "  " + cppType(element) + " kir_value = " + cppCoerce(element, s.Value.Type, value) + ";\n"
	if nativeStructArrayValue(s.Type) {
		// C++ aggregate replacement evaluates the RHS before selecting the slot.
		staging = rhs + staging
	} else {
		staging += rhs
	}
	return padding + "{\n" + staging +
		padding + "  " + target + " = kir_value;\n" + padding + "}\n", nil
}

const cppArrayPrelude = `
#include <algorithm>
#include <array>

template <typename T, std::size_t N, typename I>
static inline bool kir_array_in_range(const std::array<T, N>&, I index) noexcept {
  if constexpr (std::is_signed_v<I>) { if (index < 0) return false; }
  return static_cast<std::uint64_t>(index) < N;
}
`
