package kir

import (
	"fmt"
	"strings"
)

// A move range gives the vector its final length before allocating.
// Evaluate each expression once, left to right. Calls and nested expressions
// with effects retain separate full-expression boundaries so their temporary
// borrows and destructors finish before evaluating the next operand.
func emitCPPOwnedArrayLiteral(e Expression, args []string) string {
	if len(args) == 0 {
		return cppType(e.Type) + "{}"
	}
	stage := false
	for _, arg := range e.Arguments {
		if arg.Op != "variable" && !(arg.Op == "owned-new" && len(arg.Arguments) == 1 &&
			nativeAggregateScalar(arg.Arguments[0].Type) && cppReadOnlyOperand(arg.Arguments[0])) {
			stage = true
			break
		}
	}
	var out strings.Builder
	out.WriteString("([&]() noexcept {\n")
	items := make([]string, len(args))
	for i, a := range args {
		items[i] = cppOwnedArrayOperand(e.Arguments[i], a)
		if stage {
			fmt.Fprintf(&out, "  auto kir_box_arg%d = %s;\n", i, items[i])
			items[i] = fmt.Sprintf("std::move(kir_box_arg%d)", i)
		}
	}
	fmt.Fprintf(&out, "  std::array<%s, %d> kir_box_items{%s};\n", cppType(e.Arguments[0].Type), len(items), strings.Join(items, ", "))
	fmt.Fprintf(&out, "  return %s(std::make_move_iterator(kir_box_items.begin()), std::make_move_iterator(kir_box_items.end()));\n}())", cppType(e.Type))
	return out.String()
}
