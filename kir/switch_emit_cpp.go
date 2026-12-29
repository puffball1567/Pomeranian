package kir

import (
	"fmt"
	"strconv"
	"strings"
)

// An integer switch whose labels are all distinct constants is emitted as a
// C++ switch on the subject ([stmt.switch]). Runtime case labels are a
// Pomeranian extension: native C++ case labels cannot contain them, so
// evaluate the subject once and test cases from left to right. A native switch preserves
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
	if labels, ok := cppConstantSwitchLabels(statement, reads, functions, effects); ok && !ordered {
		emitCPPNativeSwitch(&output, statement.Cases, labels, bodies, valueName, inner)
	} else if ordered {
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

// cppConstantSwitchLabels returns the C++ case labels of each case when the
// subject is an integer and every label is an integer constant with a
// distinct value.
func cppConstantSwitchLabels(statement Statement, reads map[string]string, functions map[string]Function, effects map[string]bool) ([][]string, bool) {
	subjectType := statement.Value.Type
	if !isRuntimeInteger(subjectType) {
		return nil, false
	}
	seen := map[string]bool{}
	labels := make([][]string, len(statement.Cases))
	for i, c := range statement.Cases {
		for _, value := range c.Values {
			if value.Op != "constant" || !isInteger(value.Type) {
				return nil, false
			}
			key := value.Value
			if parsed, err := strconv.ParseInt(value.Value, 0, 64); err == nil {
				key = strconv.FormatInt(parsed, 10)
			}
			if seen[key] {
				return nil, false
			}
			seen[key] = true
			code, err := emitCPPExpressionWithEffects(value, reads, functions, effects)
			if err != nil {
				return nil, false
			}
			labels[i] = append(labels[i], cppCoerce(subjectType, value.Type, code))
		}
	}
	return labels, true
}

func emitCPPNativeSwitch(out *strings.Builder, cases []SwitchCase, labels [][]string, bodies []string, value, pad string) {
	out.WriteString(pad + "switch (" + value + ") {\n")
	for i, c := range cases {
		var heads []string
		for _, label := range labels[i] {
			heads = append(heads, "case "+label+":")
		}
		if c.Default {
			heads = append(heads, "default:")
		}
		out.WriteString(pad + strings.Join(heads, " ") + " {\n" + bodies[i] + pad + "}\n")
		if c.Fallthrough {
			out.WriteString(pad + "[[fallthrough]];\n")
		}
	}
	out.WriteString(pad + "}\n")
}
