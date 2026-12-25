package kir

import (
	"fmt"
	"strings"
)

func isArrayFind(op string) bool {
	return op == "array-find" || op == "array-findLast" || op == "array-findOr" || op == "array-findLastOr"
}

func arrayAlgorithmArity(op string) int {
	if ownedArrayFindFallback(op) || op == "array-reduce" || op == "array-reduceRight" || op == "array-findOr" || op == "array-findLastOr" {
		return 3
	}
	return 2
}

func validateArrayFindResult(e Expression, element Type) error {
	if arrayAlgorithmArity(e.Op) == 3 {
		if e.Type != element || e.Arguments[2].Type != element {
			return fmt.Errorf("array find fallback/result must match the element type")
		}
	} else if !matchesRecordLayout(e.Type, []RecordField{{"ok", TypeBool}, {"value", element}}) {
		return fmt.Errorf("array find requires an {ok: boolean, value: element} result")
	}
	return nil
}

func emitCPPArrayFind(e Expression, args []string, callbackArity ...int) string {
	var out strings.Builder
	arity := arrayAlgorithmArity(e.Op)
	captures := len(args) - arity
	parameterCount := arrayCallbackParameterCount(e, callbackArity)
	fmt.Fprintf(&out, "([&]() noexcept -> %s { const auto kir_find_input = %s; auto kir_find_callback = %s; ", cppType(e.Type), args[0], args[1])
	// The environment is part of predicate evaluation, before the eager fallback.
	var callArgs []string
	for i, capture := range args[arity:] {
		name := fmt.Sprintf("kir_find_capture_%d", i)
		fmt.Fprintf(&out, "const auto %s = %s; ", name, capture)
		callArgs = append(callArgs, name)
	}
	if arity == 3 {
		fmt.Fprintf(&out, "const auto kir_find_fallback = %s; ", args[2])
	}
	callArgs = append(callArgs, "kir_find_input[kir_find_index]")
	if parameterCount == captures+2 {
		callArgs = append(callArgs, "static_cast<std::int64_t>(kir_find_index)")
	}
	if e.Op == "array-findLast" || e.Op == "array-findLastOr" {
		out.WriteString("for (std::size_t kir_find_index = kir_find_input.size(); kir_find_index > 0;) { --kir_find_index; ")
	} else {
		out.WriteString("for (std::size_t kir_find_index = 0; kir_find_index < kir_find_input.size(); ++kir_find_index) { ")
	}
	fmt.Fprintf(&out, "if (kir_find_callback == nullptr) kir_trap(); if (kir_find_callback(%s)) return ", strings.Join(callArgs, ", "))
	if arity == 3 {
		out.WriteString("kir_find_input[kir_find_index]; } return kir_find_fallback; ")
	} else {
		fmt.Fprintf(&out, "%s{true, kir_find_input[kir_find_index]}; } return %s{}; ", cppType(e.Type), cppType(e.Type))
	}
	out.WriteString("}())")
	return out.String()
}
