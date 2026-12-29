package kir

import (
	"fmt"
	"strings"
)

// Match the complete lvalue path, including the root. Equal record layouts
// alone do not imply that two vectors share the same storage.
func cppSameEditPath(s Statement, receiver Expression, f Function) bool {
	if receiver.Type != s.Value.Type || s.KoichiroMove || s.MaintainsInvariant {
		return false
	}
	for i := len(s.Fields) - 1; i >= 0; i-- {
		if receiver.Op != "record-field" || receiver.Name != s.Fields[i] || len(receiver.Arguments) != 1 {
			return false
		}
		receiver = receiver.Arguments[0]
	}
	if receiver.Op != "variable" || receiver.Name != s.Name {
		return false
	}
	for _, p := range f.Parameters {
		if p.Name == s.Name && (p.Ownership != OwnershipValue || p.CPPAlias != "") {
			return false
		}
	}
	return true
}

// These arguments run before the first write. Only direct, nonthrowing
// scalar helpers with independent inputs can cross the snapshot boundary.
func cppStableEditArgument(e Expression, functions map[string]Function, effects map[string]bool) bool {
	if cppReadOnlyOperand(e) {
		return true
	}
	switch e.Op {
	case "dynamic-read", "dynamic-len":
		return cppScalarBorrow(e)
	case "record-field":
		return len(e.Arguments) == 1 && nativeAggregateScalar(e.Type) &&
			cppStableEditArgument(e.Arguments[0], functions, effects)
	case "record-new":
		// A literal is independent only after every field has been evaluated.
		if !cppScalarLocalValue(e.Type) {
			return false
		}
	case "call":
		fn, ok := functions[e.Target]
		if !ok || effects[e.Target] || fn.Throws || fn.ForeignCPP != nil ||
			fn.hasCPPAliasParameters() || !nativeAggregateScalar(fn.Result) ||
			len(fn.Parameters) != len(e.Arguments) {
			return false
		}
		for _, p := range fn.Parameters {
			if !nativeAggregateScalar(p.Type) {
				return false
			}
		}
	case "select", "binary", "unary", "convert":
		if !nativeAggregateScalar(e.Type) {
			return false
		}
	default:
		return false
	}
	for _, arg := range e.Arguments {
		if !cppStableEditArgument(arg, functions, effects) {
			return false
		}
	}
	return true
}

func cppEditDestination(s Statement, edit Expression, f Function, bindings map[string]string,
	functions map[string]Function, effects map[string]bool) string {
	if s.Op == "value-set" {
		// Index expressions can change between address selection and the edit.
		// Only static field selectors identify the same storage unconditionally.
		s.Fields = make([]string, len(s.Path))
		for i, step := range s.Path {
			if step.Index != nil || step.Field == "" {
				return ""
			}
			s.Fields[i] = step.Field
		}
	}
	if !cppSameEditPath(s, edit.Arguments[0], f) {
		return ""
	}
	for _, arg := range edit.Arguments[1:] {
		if !cppStableEditArgument(arg, functions, effects) {
			return ""
		}
	}
	dst := bindings[s.Name]
	if len(s.Fields) != 0 {
		path, typ, ok := recordPath(s.Type, s.Fields)
		if !ok || typ != s.Value.Type {
			return ""
		}
		dst += path
	}
	return dst
}

func emitCPPStagedAppend(s Statement, f Function, bindings, reads map[string]string,
	functions map[string]Function, effects map[string]bool, padding string) (string, error) {
	e := s.Value
	if e == nil || e.Op != "dynamic-append" || len(e.Arguments) < 2 {
		return "", nil
	}
	element, ok := DynamicArrayInfo(e.Type)
	if !ok || !cppScalarLocalValue(element) {
		return "", nil
	}
	// Keep the ordinary move lowering for local appends with simple operands.
	if s.Op == "assign" && cppCanReuseEditReceiver(s, *e, f) {
		return "", nil
	}
	dst := cppEditDestination(s, *e, f, bindings, functions, effects)
	if dst == "" {
		return "", nil
	}
	var b strings.Builder
	b.WriteString(padding + "{\n")
	for i, arg := range e.Arguments[1:] {
		value, err := emitCPPExpressionWithEffects(arg, reads, functions, effects)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "%s  const auto kir_append_%d = %s;\n", padding, i, value)
	}
	for i := range e.Arguments[1:] {
		fmt.Fprintf(&b, "%s  %s.push_back(kir_append_%d);\n", padding, dst, i)
	}
	b.WriteString(padding + "}\n")
	return b.String(), nil
}
