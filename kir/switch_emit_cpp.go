package kir

import (
	"fmt"
	"strings"
)

// Native C++ case labels cannot contain runtime expressions. Evaluate the
// subject once and test cases from left to right. A native switch preserves
// break, continue and fallthrough without a synthetic loop. A string subject
// owns its snapshot and releases it on every normal exit path.
func emitCPPSwitch(function Function, statement Statement, bindings map[string]string, bindingTypes map[string]Type, functions map[string]Function, localIndex *int, indent int, effects map[string]bool, proof cppContractProof) (string, error) {
	reads := cppContractReads(bindings, bindingTypes, proof.writes)
	subject, err := emitCPPExpressionWithEffects(*statement.Value, reads, functions, effects)
	if err != nil {
		return "", err
	}
	valueName := fmt.Sprintf("kir_switch_value%d", *localIndex)
	caseName := fmt.Sprintf("kir_switch_case%d", *localIndex)
	*localIndex++
	var output strings.Builder
	padding := strings.Repeat("  ", indent)
	inner := padding + "  "
	output.WriteString(padding + "{\n")
	output.WriteString(inner + "[[maybe_unused]] const " + cppType(statement.Value.Type) + " " + valueName + " = " + subject + ";\n")
	ordered := cppSwitchMoves(statement.Cases, bindingTypes, functions)
	checks := make([]string, len(statement.Cases))
	bodies := make([]string, len(statement.Cases))
	bodyIndent := indent + 2
	if ordered {
		bodyIndent++
	}
	for i, c := range statement.Cases {
		comparisons := make([]string, len(c.Values))
		for j, value := range c.Values {
			code, err := emitCPPExpressionWithEffects(value, reads, functions, effects)
			if err != nil {
				return "", err
			}
			comparisons[j] = "(" + valueName + " == " + cppCoerce(statement.Value.Type, value.Type, code) + ")"
		}
		checks[i] = strings.Join(comparisons, " || ")
		body, err := emitCPPStatements(function, c.Body, copyNames(bindings), copyTypes(bindingTypes), functions, localIndex, bodyIndent, effects, proof)
		if err != nil {
			return "", err
		}
		if !c.Fallthrough && blockExits(c.Body)&exitNext != 0 {
			body += strings.Repeat("  ", bodyIndent) + "break;\n"
		}
		bodies[i] = body
	}
	if ordered {
		emitCPPOrderedSwitch(&output, statement.Cases, checks, bodies, caseName, inner)
	} else {
		output.WriteString(inner + "int " + caseName + " = -1;\n")
		emitCPPCaseSearch(&output, statement.Cases, checks, caseName, inner)
		emitCPPCaseBodies(&output, statement.Cases, bodies, caseName, inner)
	}
	output.WriteString(padding + "}\n")
	return output.String(), nil
}

func emitCPPCaseSearch(out *strings.Builder, cases []SwitchCase, checks []string, index, pad string) {
	prefix := "if"
	for i, c := range cases {
		if !c.Default {
			fmt.Fprintf(out, "%s%s (%s) %s = %d;\n", pad, prefix, checks[i], index, i)
			prefix = "else if"
		}
	}
}

func emitCPPCaseBodies(out *strings.Builder, cases []SwitchCase, bodies []string, index, pad string) {
	out.WriteString(pad + "switch (" + index + ") {\n")
	for i, c := range cases {
		label := fmt.Sprintf("case %d", i)
		if c.Default {
			label = "default"
		}
		out.WriteString(pad + label + ": {\n" + bodies[i] + pad + "}\n")
		if c.Fallthrough {
			out.WriteString(pad + "[[fallthrough]];\n")
		}
	}
	out.WriteString(pad + "}\n")
}
