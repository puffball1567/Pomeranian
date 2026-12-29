package kir

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

// Public named-field records retain their existing concrete ABI names. Only
// private canonical-slot records share structural C++ template families.
func cppLibraryRecordName(t Type) string {
	return fmt.Sprintf("r%x", sha256.Sum256([]byte(t)))
}

// Records have readable public fields, separate from the private canonical
// slots. Callbacks containing records need an ABI adapter with state and are
// deliberately excluded; a record may still contain ordinary public callbacks.
func libraryTypeContainsRecord(t Type) bool {
	if isRecord(t) {
		return true
	}
	if _, element, ok := ArrayInfo(t); ok {
		return libraryTypeContainsRecord(element)
	}
	if parameters, result, ok := FunctionInfo(t); ok {
		if libraryTypeContainsRecord(result) {
			return true
		}
		for _, p := range parameters {
			if libraryTypeContainsRecord(p) {
				return true
			}
		}
	}
	return false
}

func cppLibraryType(t Type, namespace string) string {
	if isNativeStruct(t) {
		return "::" + cABIStructName(t)
	}
	if isRecord(t) {
		return "::" + namespace + "::types::records::" + cppLibraryRecordName(t)
	}
	if n, element, ok := ArrayInfo(t); ok {
		return fmt.Sprintf("::std::array<%s, %d>", cppLibraryType(element, namespace), n)
	}
	// Export namespaces and field names may themselves be named std. Public
	// type references must never depend on unqualified namespace lookup.
	return strings.ReplaceAll(cppType(t), "std::", "::std::")
}

// Walk public signatures only: local records must never appear in the header.
// Dependencies precede their users for both struct definitions and adapters.
func libraryRecordTypes(m Module) []Type {
	functions := functionMap(m)
	seen := map[Type]bool{}
	var result []Type
	var visit func(Type)
	visit = func(t Type) {
		if seen[t] || !libraryTypeContainsRecord(t) {
			return
		}
		seen[t] = true
		if fields, ok := RecordInfo(t); ok {
			for _, f := range fields {
				visit(f.Type)
			}
		}
		if _, element, ok := ArrayInfo(t); ok {
			visit(element)
		}
		result = append(result, t)
	}
	for _, e := range m.Exports {
		f := functions[e.Symbol]
		for _, p := range f.Parameters {
			visit(p.Type)
		}
		visit(f.Result)
	}
	return result
}

func cppLibraryRecordDeclarations(m Module, namespace string) string {
	types := libraryRecordTypes(m)
	if len(types) == 0 {
		return ""
	}
	var out strings.Builder
	out.WriteString("namespace types { namespace records {\n")
	for _, t := range types {
		fields, ok := RecordInfo(t)
		if !ok {
			continue
		}
		name := cppLibraryRecordName(t)
		fmt.Fprintf(&out, "struct %s {\n", name)
		for _, f := range fields {
			fmt.Fprintf(&out, "  %s %s{};\n", cppLibraryType(f.Type, namespace), f.Name)
		}
		if comparableValueType(t) {
			fmt.Fprintf(&out, "  bool operator==(const %s&) const noexcept = default;\n", name)
		}
		out.WriteString("};\n")
	}
	out.WriteString("}\nnamespace functions {\n")
	functions := functionMap(m)
	for _, e := range m.Exports {
		f := functions[e.Symbol]
		fmt.Fprintf(&out, "namespace %s {\n", e.Name)
		fmt.Fprintf(&out, "using Result = %s;\n", cppLibraryType(f.Result, namespace))
		for i, p := range f.Parameters {
			fmt.Fprintf(&out, "using Parameter%d = %s;\n", i, cppLibraryType(p.Type, namespace))
		}
		out.WriteString("}\n")
	}
	out.WriteString("}\n}\n")
	return out.String()
}

func cppLibraryTransfer(t Type, expression, direction string) string {
	if libraryTypeContainsRecord(t) {
		return "::kir_library_to_" + direction + "(::std::move(" + expression + "))"
	}
	if typeUsesStrings(t) {
		return "::std::move(" + expression + ")"
	}
	return expression
}

func cppLibraryRecordAdapters(m Module, namespace string) string {
	types := libraryRecordTypes(m)
	if len(types) == 0 {
		return ""
	}
	var out strings.Builder
	out.WriteString("namespace {\n")
	for _, t := range types {
		for _, direction := range []string{"private", "public"} {
			input, output := cppLibraryType(t, namespace), cppType(t)
			if direction == "public" {
				input, output = output, input
			}
			fmt.Fprintf(&out, "[[maybe_unused]] static %s kir_library_to_%s(%s value [[maybe_unused]]) noexcept {\n", output, direction, input)
			if fields, ok := RecordInfo(t); ok {
				fmt.Fprintf(&out, "  %s result{};\n", output)
				for i, f := range fields {
					from, to := f.Name, recordSlot(i)
					if direction == "public" {
						from, to = to, from
					}
					fmt.Fprintf(&out, "  result.%s = %s;\n", to, cppLibraryTransfer(f.Type, "value."+from, direction))
				}
			} else if _, element, ok := ArrayInfo(t); ok {
				// These arrays have record leaves with default member initializers.
				// Default initialization constructs those leaves before assignment.
				// Clang 14 can crash while forming a nested aggregate's empty list.
				fmt.Fprintf(&out, "  %s result;\n", output)
				fmt.Fprintf(&out, "  for (std::size_t i = 0; i < value.size(); ++i) result[i] = %s;\n", cppLibraryTransfer(element, "value[i]", direction))
			}
			out.WriteString("  return result;\n}\n")
		}
	}
	out.WriteString("}\n")
	return out.String()
}
