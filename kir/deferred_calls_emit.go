package kir

import (
	"fmt"
	"strings"
)

func emitCPPDeferredCall(s Statement, bindings map[string]string, functions map[string]Function, localIndex *int, indent int, effects map[string]bool) (string, error) {
	var out strings.Builder
	padding := strings.Repeat("  ", indent)
	if s.Destructor {
		// The nonmovable guard is declared after its receiver and is therefore
		// destroyed first, including during unwinding and loop exits.
		receiver := bindings[s.Value.Arguments[0].Name]
		target := functions[s.Value.Target].Symbol
		fmt.Fprintf(&out, "%s[[maybe_unused]] auto kir_cleanup_%d = kir_defer_guard([&%s]() noexcept { ::%s(%s); });\n",
			padding, *localIndex, receiver, target, receiver)
		*localIndex++
		return out.String(), nil
	}
	fmt.Fprintf(&out, "%s[[maybe_unused]] auto kir_deferred_%d = [&]() noexcept {\n", padding, *localIndex)
	*localIndex++
	args := make([]string, len(s.Value.Arguments))
	captures := make([]string, len(s.Value.Arguments))
	for i, a := range s.Value.Arguments {
		value, err := emitCPPExpressionWithEffects(a, bindings, functions, effects)
		if err != nil {
			return "", err
		}
		args[i] = fmt.Sprintf("kir_snapshot_%d", i)
		captures[i] = fmt.Sprintf("%s = std::move(%s)", args[i], args[i])
		fmt.Fprintf(&out, "%s  auto %s = %s;\n", padding, args[i], value)
	}
	// Call lowering may replace argument names with coercion expressions. A
	// lambda capture list must retain the original snapshot identifiers.
	call, err := emitCPPExpressionOperation(*s.Value, bindings, functions, args)
	if err != nil {
		return "", err
	}
	fmt.Fprintf(&out, "%s  return kir_defer_guard([%s]() noexcept { ::%s; });\n%s}();\n", padding, strings.Join(captures, ", "), call, padding)
	return out.String(), nil
}
