package kir

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/token"
	"strconv"
	"strings"
)

// NativeStructFields preserves the declaration order of a plain C++ struct.
func NativeStructFields(t Type) ([]RecordField, bool) {
	fields, _, ok := nativeStructDescriptor(t)
	if !ok {
		return nil, false
	}
	for _, field := range fields {
		if _, ok := nativeStructMemberStorage(field.Type); !ok {
			return nil, false
		}
	}
	return fields, true
}

// NativeStructType encodes a named native struct without explicit alignment.
// The fields keep the given declaration order. The result is valid only if
// NativeStructFields accepts it.
func NativeStructType(name string, fields []RecordField) Type {
	encoded, _ := json.Marshal(fields)
	return Type("native-struct:" + name + ":" + string(encoded))
}

func nativeStructDescriptor(t Type) ([]RecordField, [][]nativeAlignment, bool) {
	// Bound the recursively quoted descriptor on both sides of KIR transport.
	const maxDescriptorBytes = 64 << 10
	body, ok := strings.CutPrefix(string(t), "native-struct:")
	name, encoded, separated := strings.Cut(body, ":")
	if !ok || !separated || len(t) > maxDescriptorBytes || !validNativeStructName(name) {
		return nil, nil, false
	}
	cText, encoded, hasC := strings.Cut(encoded, ":")
	if cText, hasC = strings.CutPrefix(cText, "c="); !hasC {
		cText, encoded = "", body[len(name)+1:]
	}
	alignmentText, encoded, valid := splitNativeAlignment(encoded)
	if !valid || hasC && alignmentText != "" {
		return nil, nil, false
	}
	var fields []RecordField
	if json.Unmarshal([]byte(encoded), &fields) != nil || fields == nil || len(fields) > 64 {
		return nil, nil, false
	}
	canonical, _ := json.Marshal(fields)
	if string(canonical) != encoded {
		return nil, nil, false
	}
	names := make(map[string]bool, len(fields))
	for _, field := range fields {
		if !portableLibraryName(field.Name) || names[field.Name] {
			return nil, nil, false
		}
		names[field.Name] = true
	}
	if hasC {
		if _, ok := parseNativeCBinding(cText, fields); !ok {
			return nil, nil, false
		}
	}
	alignments, ok := parseNativeAlignments(alignmentText, len(fields)+1)
	return fields, alignments, ok
}

func validNativeStructName(name string) bool {
	if scope, member, scoped := strings.Cut(name, "/"); scoped {
		number, ok := strings.CutPrefix(scope, "m")
		module, err := strconv.ParseUint(number, 10, 32)
		if !ok || err != nil || module == 0 || strconv.FormatUint(module, 10) != number {
			return false
		}
		name = member
	}
	return name != "_" && token.IsIdentifier(name)
}

func isNativeStruct(t Type) bool {
	_, ok := NativeStructFields(t)
	return ok
}

// UsesNativeStructValues reports native struct storage or a by-value signature.
// Pure layout queries carry their struct type as a type argument.
func (m Module) UsesNativeStructValues() bool {
	for _, fn := range m.Functions {
		if nativeStructValueType(fn.Result) {
			return true
		}
		for _, parameter := range fn.Parameters {
			if nativeStructValueType(parameter.Type) {
				return true
			}
		}
		found := false
		walkStatementExpressions(fn.Body, func(e Expression) {
			found = found || nativeStructValueType(e.Type)
		})
		if found {
			return true
		}
	}
	return false
}

func nativeStructMember(t Type, name string) Type {
	fields, _ := NativeStructFields(t)
	for _, field := range fields {
		if field.Name == name {
			return field.Type
		}
	}
	return ""
}

func nativeStructOperation(op string) bool {
	return op == "native-struct-new" || op == "native-struct-read" || op == "native-struct-write" || nativeStructArrayAccess(op)
}

func nativeStructWrite(op string) bool {
	return op == "native-struct-write" || op == "native-struct-array-write"
}

func nativeStructLValue(e Expression) (string, bool) {
	for (e.Op == "native-struct-read" || e.Op == "native-struct-array-read" || e.Op == "array-index") && len(e.Arguments) > 0 {
		e = e.Arguments[0]
	}
	return e.Name, e.Op == "variable"
}

func validateNativeStructExpression(e Expression) error {
	named := e.Op != "native-struct-new"
	if (e.Name != "") != named || e.Value != "" || (e.Operator != "" && !nativeStructWrite(e.Op)) || e.Target != "" ||
		e.Intrinsic != "" || len(e.TypeArguments) != 0 {
		return fmt.Errorf("invalid native struct operation")
	}
	args := e.Arguments
	if err := validateNativeBitFieldUse(e); err != nil {
		return err
	}
	switch e.Op {
	case "native-struct-new":
		fields, ok := NativeStructFields(e.Type)
		if !ok || len(e.Fields) != len(args) {
			break
		}
		index := 0
		for i, name := range e.Fields {
			for index < len(fields) && fields[index].Name != name {
				index++
			}
			if index == len(fields) || !validNativeStructInitializer(fields[index].Type, args[i]) {
				return fmt.Errorf("native struct initializer requires compatible members in declaration order")
			}
			index++
		}
		return nil
	case "native-struct-read":
		if len(args) == 1 && !strings.HasPrefix(string(e.Type), "array:") && e.Type == nativeStructMember(args[0].Type, e.Name) {
			return nil
		}
	case "native-struct-write":
		if len(args) != 2 || e.Type != TypeVoid {
			break
		}
		member := nativeStructMember(args[0].Type, e.Name)
		if _, ok := nativeStructLValue(args[0]); !ok || member == "" || strings.HasPrefix(string(member), "array:") {
			break
		}
		if e.Operator != "" {
			if _, bitField := nativeBitField(args[0].Type, e.Name); bitField &&
				!(plainNativeMemberPath(args[0]) && (args[1].Op == "constant" || plainNativeMemberPath(args[1]))) {
				return fmt.Errorf("compound update of C bit-field %s requires a named receiver and a constant or named operand", e.Name)
			}
			return validateCompoundUpdate(Function{}, member, e.Operator, args[1])
		}
		if args[1].Type == member {
			return nil
		}
	case "native-struct-array-read", "native-struct-array-ref", "native-struct-array-write", "native-struct-array-length":
		return validateNativeStructArrayAccess(e)
	}
	return fmt.Errorf("native struct operand or result does not match the named member")
}

func cppNativeStructName(t Type) string {
	if binding, ok := nativeStructCBinding(t); ok {
		return "::" + binding.Symbol
	}
	return fmt.Sprintf("kir_native_struct_%x", sha256.Sum256([]byte(t)))
}

func emitCPPNativeStructInitializer(e Expression, emit func(Expression) (string, error)) (string, error) {
	if len(e.Arguments) == 0 {
		return cppNativeStructName(e.Type) + "{}", nil
	}
	fields, _ := NativeStructFields(e.Type)
	initializers := make([]string, 0, len(fields))
	index := 0
	for _, field := range fields {
		value := "{}"
		if index < len(e.Fields) && e.Fields[index] == field.Name {
			argument := e.Arguments[index]
			var err error
			if _, _, ok := NativeStructArrayShape(field.Type); ok {
				value, err = emitCPPNativeArrayBraces(argument, field.Type, emit)
			} else {
				value, err = emit(argument)
				value = cppCoerce(field.Type, argument.Type, value)
				if _, bitField := nativeBitField(e.Type, field.Name); bitField {
					value = "kir_bit_field_value<" + cppType(field.Type) + ">(" + value + ")"
				}
			}
			if err != nil {
				return "", err
			}
			index++
		}
		initializers = append(initializers, "."+field.Name+" = "+value)
	}
	return cppNativeStructName(e.Type) + "{" + strings.Join(initializers, ", ") + "}", nil
}
