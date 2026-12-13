package kir

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
)

// NativeUnionFields returns the named, trivial scalar members of a native union.
func NativeUnionFields(t Type) ([]RecordField, bool) {
	fields, _, ok := nativeUnionDescriptor(t)
	return fields, ok
}

func nativeUnionDescriptor(t Type) ([]RecordField, [][]nativeAlignment, bool) {
	body, ok := strings.CutPrefix(string(t), "native-union:")
	if !ok || len(t) > 64<<10 {
		return nil, nil, false
	}
	alignmentText, body, ok := splitNativeAlignment(body)
	if !ok {
		return nil, nil, false
	}
	var fields []RecordField
	if json.Unmarshal([]byte(body), &fields) != nil || len(fields) == 0 || len(fields) > 64 {
		return nil, nil, false
	}
	encoded, _ := json.Marshal(fields)
	if string(encoded) != body {
		return nil, nil, false
	}
	names := make(map[string]bool, len(fields))
	for _, field := range fields {
		if !nativeAggregateScalar(field.Type) || !portableLibraryName(field.Name) || names[field.Name] {
			return nil, nil, false
		}
		names[field.Name] = true
	}
	alignments, ok := parseNativeAlignments(alignmentText, len(fields)+1)
	return fields, alignments, ok
}

func isNativeUnion(t Type) bool {
	_, ok := NativeUnionFields(t)
	return ok
}

func nativeUnionMember(t Type, name string) Type {
	fields, _ := NativeUnionFields(t)
	for _, field := range fields {
		if field.Name == name {
			return field.Type
		}
	}
	return ""
}

func nativeUnionOperation(op string) bool {
	return op == "native-union-new" || op == "native-union-value-init" || op == "native-union-read" || op == "native-union-write"
}

func validateNativeUnionExpression(e Expression) error {
	named := e.Op != "native-union-value-init"
	if (e.Name != "") != named || e.Value != "" || e.Operator != "" || e.Target != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 {
		return fmt.Errorf("invalid native union member operation")
	}
	args := e.Arguments
	switch e.Op {
	case "native-union-value-init":
		if len(args) == 0 && isNativeUnion(e.Type) {
			return nil
		}
	case "native-union-new":
		if len(args) == 1 && args[0].Type == nativeUnionMember(e.Type, e.Name) {
			return nil
		}
	case "native-union-read":
		if len(args) == 1 && args[0].Op == "variable" && e.Type == nativeUnionMember(args[0].Type, e.Name) {
			return nil
		}
	case "native-union-write":
		if len(args) == 2 && args[0].Op == "variable" && e.Type == TypeVoid && args[1].Type == nativeUnionMember(args[0].Type, e.Name) {
			return nil
		}
	}
	return fmt.Errorf("native union operand or result does not match the named member")
}

func cppNativeUnionName(t Type) string {
	return fmt.Sprintf("kir_native_union_%x", sha256.Sum256([]byte(t)))
}

func emitCPPNativeUnion(e Expression, args []string) string {
	switch e.Op {
	case "native-union-value-init":
		return cppNativeUnionName(e.Type) + "{}"
	case "native-union-new":
		return cppNativeUnionName(e.Type) + "{." + e.Name + " = " + args[0] + "}"
	case "native-union-read":
		return args[0] + "." + e.Name
	default:
		return args[0] + "." + e.Name + " = " + args[1]
	}
}
