package kir

// A fresh value copy followed immediately by a plain append needs just one
// allocation for the final string. Keep the source live and unchanged. Only
// the C++ statement list is rewritten, after validation and ownership inference.
func cppFoldStringCopyAppend(body []Statement) []Statement {
	var out []Statement
	start := 0
	for i := 0; i+1 < len(body); i++ {
		local := body[i]
		if local.Op != "declare" || local.Value == nil || local.Value.Op != "variable" ||
			local.CPPAlias != "" || local.ReadOnly || local.KoichiroMove || local.Type != local.Value.Type {
			continue
		}
		next := body[i+1]
		if next.Name != local.Name || next.Value == nil || next.MaintainsInvariant || next.KoichiroMove {
			continue
		}
		value := cppCopyWithSuffix(local, next)
		if value == nil {
			continue
		}
		local.Value = value
		out = append(out, body[start:i]...)
		out = append(out, local)
		i++
		start = i + 1
	}
	if out == nil {
		return body
	}
	return append(out, body[start:]...)
}

func cppCopyWithSuffix(local, next Statement) *Expression {
	suffix := *next.Value
	field := ""
	switch {
	case local.Type == TypeString && cppStringAppendAssignment(next, Function{}):
		suffix = suffix.Arguments[1]
	case next.Op == "value-update" && next.Operator == "+" && len(next.Path) == 1 && next.Path[0].Field != "":
		field = next.Path[0].Field
	default:
		return nil
	}
	if suffix.Type != TypeString || (suffix.Op != "variable" && suffix.Op != "string-literal") || suffix.Name == local.Name {
		return nil
	}
	join := func(prefix Expression) Expression {
		return Expression{Op: "string-concat", Type: TypeString, Arguments: []Expression{prefix, suffix}}
	}
	if field == "" {
		value := join(*local.Value)
		return &value
	}

	// Construct ordinary value fields in layout order. Preserve the original
	// copy for records with owners, native lifetimes or indexed writes.
	fields, ok := RecordInfo(local.Type)
	if !ok {
		return nil
	}
	result := Expression{Op: "record-new", Type: local.Type}
	found := false
	for _, f := range fields {
		if f.Type != TypeString && !cppPlainRecordField(f.Type) {
			return nil
		}
		read := Expression{Op: "record-field", Type: f.Type, Name: f.Name, Arguments: []Expression{*local.Value}}
		if f.Name == field && f.Type == TypeString {
			read = join(read)
			found = true
		}
		result.Fields = append(result.Fields, f.Name)
		result.Arguments = append(result.Arguments, read)
	}
	if !found {
		return nil
	}
	return &result
}
