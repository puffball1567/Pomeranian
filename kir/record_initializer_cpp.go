package kir

import "strings"

// C++ aggregate initialization evaluates clauses in declaration order.
// A fresh Box can be constructed directly in its destination. Keep staging
// named owners and reordered fields to preserve the timing of transfers.
func cppRecordInitializer(e Expression, arguments []string) (string, bool) {
	fields, ok := RecordInfo(e.Type)
	if !ok || len(fields) != len(e.Fields) {
		return "", false
	}
	for i, field := range fields {
		freshBox := isOwnedScalar(field.Type) && e.Arguments[i].Op == "owned-new"
		if field.Name != e.Fields[i] || !(freshBox || cppPlainRecordField(field.Type)) {
			return "", false
		}
	}
	values := make([]string, len(fields))
	for i, field := range fields {
		values[i] = cppCoerce(field.Type, e.Arguments[i].Type, arguments[i])
	}
	return cppType(e.Type) + "{" + strings.Join(values, ", ") + "}", true
}

func cppPlainRecordField(t Type) bool {
	if isRuntimeInteger(t) || t == TypeBool {
		return true
	}
	if _, element, ok := ArrayInfo(t); ok {
		return cppPlainRecordField(element)
	}
	fields, ok := RecordInfo(t)
	if !ok {
		return false
	}
	for _, field := range fields {
		if !cppPlainRecordField(field.Type) {
			return false
		}
	}
	return true
}
