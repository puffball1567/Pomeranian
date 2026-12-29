package kir

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
)

func recordSlot(index int) string { return fmt.Sprintf("F%d", index) }
func cppRecordBaseName(typ Type) string {
	fields, _ := recordFields(typ)
	names := make([]string, len(fields))
	for i, field := range fields {
		names[i] = field.Name
	}
	return fmt.Sprintf("kir_records::r%x", sha256.Sum256([]byte(strings.Join(names, "\x00"))))
}

func cppRecordName(typ Type) string {
	name := cppRecordBaseName(typ)
	fields, _ := recordFields(typ)
	parameters := make([]string, len(fields))
	for i, field := range fields {
		parameters[i] = cppType(field.Type)
	}
	if len(parameters) != 0 {
		name += "<" + strings.Join(parameters, ", ") + ">"
	}
	return name
}

func recordTypeParameters(typ Type) []string {
	fields, ok := recordFields(typ)
	if !ok {
		return nil
	}
	found := map[string]bool{}
	seen := map[Type]bool{}
	var visit func(Type)
	visit = func(current Type) {
		if !strings.Contains(string(current), "parameter:") || seen[current] {
			return
		}
		seen[current] = true
		if key, value, ok := MapInfo(current); ok {
			visit(key)
			visit(value)
		}
		if name, ok := parameterTypeName(current); ok {
			found[name] = true
			return
		}
		if element, ok := DynamicArrayInfo(current); ok {
			visit(element)
		}
		if _, element, ok := ArrayInfo(current); ok {
			visit(element)
		}
		if nested, ok := recordFields(current); ok {
			for _, field := range nested {
				visit(field.Type)
			}
		}
		if parameters, result, ok := FunctionInfo(current); ok {
			for _, p := range parameters {
				visit(p)
			}
			visit(result)
		}
	}
	for _, field := range fields {
		visit(field.Type)
	}
	parameters := make([]string, 0, len(found))
	for name := range found {
		parameters = append(parameters, name)
	}
	sort.Strings(parameters)
	return parameters
}

func goRecordType(typ Type) string {
	fields, _ := RecordInfo(typ)
	var output strings.Builder
	output.WriteString("struct {")
	for i, field := range fields {
		fmt.Fprintf(&output, "%s %s;", recordSlot(i), goType(field.Type))
	}
	output.WriteString("}")
	return output.String()
}

// Collect dependencies before their users. Only fully validated value records
// enter this traversal; no source names or textual target fragments are emitted.
func moduleRecordTypes(m Module) []Type {
	seen := map[Type]bool{}
	var result []Type
	var visit func(Type)
	visit = func(typ Type) {
		if seen[typ] {
			return
		}
		seen[typ] = true
		if payload, ok := taskElement(typ); ok {
			visit(payload)
		}
		if payload, ok := channelElement(typ); ok {
			visit(payload)
		}
		if _, value, ok := MapInfo(typ); ok {
			visit(value)
		}
		if element, ok := DynamicArrayInfo(typ); ok {
			visit(element)
		}
		if params, result, ok := FunctionInfo(typ); ok {
			for _, p := range params {
				visit(p)
			}
			visit(result)
		}
		if _, element, ok := ArrayInfo(typ); ok {
			visit(element)
		}
		if fields, ok := RecordInfo(typ); ok {
			for _, field := range fields {
				visit(field.Type)
			}
			result = append(result, typ)
		}
	}
	var declarations func([]Statement)
	declarations = func(body []Statement) {
		for _, s := range body {
			visit(s.Type)
			for _, nested := range statementBodies(s) {
				declarations(nested)
			}
		}
	}
	for _, f := range m.Functions {
		visit(f.Result)
		for _, p := range f.Parameters {
			visit(p.Type)
		}
		declarations(f.Body)
		walkStatementExpressions(f.Body, func(e Expression) {
			visit(e.Type)
			for _, typ := range e.TypeArguments {
				visit(typ)
			}
		})
	}
	return result
}

func emitCPPRecords(types []Type) string {
	var output strings.Builder
	output.WriteString("\nnamespace kir_records {\n")
	seen := map[string]bool{}
	for _, typ := range types {
		baseName := strings.TrimPrefix(cppRecordBaseName(typ), "kir_records::")
		if seen[baseName] {
			continue
		}
		seen[baseName] = true
		fields, _ := RecordInfo(typ)
		classes := make([]string, len(fields))
		parameters := make([]string, len(fields))
		for i := range fields {
			parameters[i] = fmt.Sprintf("kir_field%d", i)
			classes[i] = "class " + parameters[i]
		}
		declaration, specialization, constraint, comparable := "template<>", baseName, "", "true"
		if len(classes) != 0 {
			declaration = cppRecordTemplate("template ", classes)
			arguments := cppRecordTemplate("", parameters)
			specialization += arguments
			comparable = "fields_comparable" + arguments
			constraint = " requires " + comparable
			output.WriteString(declaration + "\n")
		}
		fmt.Fprintf(&output, "struct %s {\n", baseName)
		for i, field := range fields {
			fmt.Fprintf(&output, "  kir_field%d %s{};", i, recordSlot(i))
			if isCIdentifier(field.Name) {
				fmt.Fprintf(&output, " // %s", field.Name)
			}
			output.WriteByte('\n')
		}
		fmt.Fprintf(&output, "  bool operator==(const %s&) const noexcept%s = default;\n", baseName, constraint)
		output.WriteString("};\n")
		fmt.Fprintf(&output, "%s inline constexpr bool value_comparable<%s> = %s;\n", declaration, specialization, comparable)
	}
	output.WriteString("}\n")
	return output.String()
}

func cppRecordTemplate(base string, arguments []string) string {
	inline := base + "<" + strings.Join(arguments, ", ") + ">"
	if len(inline) <= 160 {
		return inline
	}
	return base + "<\n  " + strings.Join(arguments, ",\n  ") + "\n>"
}

func emitRecordExpression(e Expression, arguments []string, cpp bool) string {
	if e.Op == "record-field" {
		i, _, _ := RecordFieldInfo(e.Arguments[0].Type, e.Name)
		return "(" + arguments[0] + ")." + recordSlot(i)
	}
	if cpp {
		if code, ok := cppRecordInitializer(e, arguments); ok {
			return code
		}
		if isOwnedRecord(e.Type) {
			return emitCPPOwnedRecord(e, arguments)
		}
	}
	typ, coerce := goType, goCoerce
	if cpp {
		typ, coerce = cppType, cppCoerce
	}
	var output strings.Builder
	if cpp {
		output.WriteString("([&]() noexcept -> " + typ(e.Type) + " { " + typ(e.Type) + " kir_value{}; ")
	} else {
		output.WriteString("(func() " + typ(e.Type) + " { var kir_value " + typ(e.Type) + "; ")
	}
	// Layout order is canonical; evaluation follows the recorded source order.
	// Each RHS is evaluated once, then assigned to its own native value field.
	for i, field := range e.Fields {
		slot, fieldType, _ := RecordFieldInfo(e.Type, field)
		fmt.Fprintf(&output, "kir_value.%s = %s; ", recordSlot(slot), coerce(fieldType, e.Arguments[i].Type, arguments[i]))
	}
	output.WriteString("return kir_value; }())")
	return output.String()
}
