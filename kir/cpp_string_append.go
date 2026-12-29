package kir

import (
	"fmt"
	"strings"
)

// Use the counted overload so embedded zero bytes are preserved and a long
// literal does not need a temporary owning string.
func cppAppendLiteral(target string, literal Expression) string {
	return fmt.Sprintf("%s.append(%s, %d)", target, cppQuotedBytes(literal.Value), len(literal.Value)/2)
}

// The index expressions have already been evaluated. A literal has no
// effects and a plain variable stays live through the checked element lookup.
// Other expressions keep their original value snapshot before that lookup.
func cppStringElementAppend(target, rhs string, arg Expression) string {
	if arg.Op == "string-literal" {
		return cppAppendLiteral(target, arg) + ";"
	}
	binding := "auto"
	if arg.Op == "variable" {
		binding = "const auto&"
	}
	return binding + " kir_rhs = " + rhs + "; auto& kir_current = " + target + "; kir_current += kir_rhs;"
}

// Build independent concatenations in one buffer. Keep expression staging
// for nonliteral operands, including snapshots across calls with effects.
func cppConcatStrings(e Expression, args []string) string {
	var body strings.Builder
	body.WriteString("([&]() noexcept -> std::string { ")
	sizes := make([]string, len(args))
	appends := make([]string, len(args))
	for i, a := range e.Arguments {
		if a.Op == "string-literal" {
			sizes[i] = fmt.Sprint(len(a.Value) / 2)
			appends[i] = cppAppendLiteral("kir_joined", a)
		} else {
			name := fmt.Sprintf("kir_text_%d", i)
			fmt.Fprintf(&body, "%s %s = %s; ", cppStringOperandBinding(e, i), name, args[i])
			sizes[i] = name + ".size()"
			appends[i] = "kir_joined.append(" + name + ")"
		}
	}
	fmt.Fprintf(&body, "std::string kir_joined; kir_joined.reserve(%s); %s; return kir_joined; }())",
		strings.Join(sizes, " + "), strings.Join(appends, "; "))
	return body.String()
}
