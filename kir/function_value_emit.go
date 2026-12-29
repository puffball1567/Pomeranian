package kir

import (
	"fmt"
	"strings"
)

func functionValueType(typ Type, cpp bool) string {
	params, result, _ := FunctionInfo(typ)
	typeName := goType
	if cpp {
		typeName = cppType
	}
	names := make([]string, len(params))
	for i, p := range params {
		names[i] = typeName(p)
	}
	if cpp {
		return "std::add_pointer_t<" + cppType(result) + "(" + strings.Join(names, ", ") + ") noexcept>"
	}
	suffix := ""
	if result != TypeVoid {
		suffix = " " + goType(result)
	}
	return "func(" + strings.Join(names, ", ") + ")" + suffix
}

func emitIndirectCall(e Expression, args []string, cpp bool) string {
	params, _, _ := FunctionInfo(e.Arguments[0].Type)
	if !cpp {
		for i, p := range params {
			args[i+1] = goCoerce(p, e.Arguments[i+1].Type, args[i+1])
		}
		return "(" + args[0] + ")(" + strings.Join(args[1:], ", ") + ")"
	}
	// Snapshot the callee before actuals, evaluate each actual once from left
	// to right, and only then invoke it. No closure or erased callable allocation.
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s {", cppType(e.Type))
	if len(e.cppCallTargets) != 0 {
		out.WriteString("\n    " + cppCallTargetsComment(e.cppCallTargets) + "\n    ")
	} else {
		out.WriteByte(' ')
	}
	fmt.Fprintf(&out, "auto kir_callee = %s; ", args[0])
	names := make([]string, len(params))
	for i, p := range params {
		local := fmt.Sprintf("kir_actual%d", i)
		operand := e.Arguments[i+1]
		value := cppCoerce(p, operand.Type, args[i+1])
		if operand.Op == "variable" && cppHeapStorageValue(p) && !isMoveOnly(p) {
			// Make the copy explicit before moving the private snapshot.
			value = cppType(p) + "(" + value + ")"
		}
		fmt.Fprintf(&out, "auto %s = %s; ", local, value)
		names[i] = local
		if p == TypeString || isArray(p) || isRecord(p) {
			// Move only the private, already-snapshotted actual. The caller's
			// source remains intact, including when later actuals refer to it.
			names[i] = "std::move(" + local + ")"
		}
	}
	out.WriteString("if (!kir_callee) __builtin_trap(); return kir_callee(" + strings.Join(names, ", ") + "); }())")
	return out.String()
}
