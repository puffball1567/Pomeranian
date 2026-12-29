package kir

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
)

// A C ABI record is a nominal native struct. Its C declaration keeps the
// source name, member order and member types, so a handwritten C definition
// in declaration order has the same layout. Structural records are
// canonicalized by field name and therefore have no C ABI representation.
//
// Members are fixed-width scalars, booleans, nested C ABI structs and nonempty
// fixed arrays of those types. Explicit alignment is not part of this profile.
func cABIStruct(typ Type) bool {
	seen := map[Type]bool{}
	var check func(Type) bool
	check = func(t Type) bool {
		if ok, visited := seen[t]; visited {
			return ok
		}
		seen[t] = false
		fields, alignments, ok := nativeStructDescriptor(t)
		if !ok || len(fields) == 0 || len(alignments) != 0 || !isNativeStruct(t) || isNativeCStruct(t) || !cABIRecordFieldName(cABIStructName(t)) {
			return false
		}
		for _, field := range fields {
			if !cABIRecordFieldName(field.Name) {
				return false
			}
			member := field.Type
			if _, element, array := NativeStructArrayShape(member); array {
				member = element
			}
			if scalar, ok := cABIScalarType(member); (!ok || scalar == "void") && !check(member) {
				return false
			}
		}
		seen[t] = true
		return true
	}
	return check(typ)
}

// cABIStructName is the source declaration name without its module scope.
func cABIStructName(typ Type) string {
	body, _ := strings.CutPrefix(string(typ), "native-struct:")
	name, _, _ := strings.Cut(body, ":")
	if _, member, scoped := strings.Cut(name, "/"); scoped {
		return member
	}
	return name
}

func cABIRecordFieldName(name string) bool {
	if !portableLibraryName(name) || name == "restrict" {
		return false
	}
	switch name {
	case "int8_t", "int16_t", "int32_t", "int64_t", "uint8_t", "uint16_t", "uint32_t", "uint64_t":
		return false
	}
	for _, suffix := range []string{"_MAX", "_MIN", "_WIDTH"} {
		base, found := strings.CutSuffix(name, suffix)
		if !found {
			continue
		}
		switch base {
		case "PTRDIFF", "SIZE", "SIG_ATOMIC", "INTMAX", "UINTMAX", "INTPTR", "UINTPTR", "WINT", "WCHAR":
			return false
		}
		for _, prefix := range []string{"INT", "INT_LEAST", "INT_FAST"} {
			width, ok := strings.CutPrefix(strings.TrimPrefix(base, "U"), prefix)
			if ok && (width == "8" || width == "16" || width == "32" || width == "64") {
				return false
			}
		}
	}
	return true
}

func cABIUsesRecord(function Function) bool {
	return isNativeStruct(function.Result) || slices.ContainsFunc(function.Parameters, func(parameter Value) bool {
		return isNativeStruct(parameter.Type)
	})
}

func cABIResultType(function Function, name string) (string, bool) {
	if cABIStruct(function.Result) {
		return "kir_cabi_" + name + "_result", true
	}
	return cABIScalarType(function.Result)
}

func cABIParameterType(function Function, name string, index int) (string, bool) {
	if cABIStruct(function.Parameters[index].Type) {
		return fmt.Sprintf("kir_cabi_%s_parameter%d", name, index), true
	}
	return cABIScalarType(function.Parameters[index].Type)
}

func cABIExportSymbol(function Function) string {
	if function.ExportSymbol != "" {
		return function.ExportSymbol
	}
	return function.Symbol
}

// cABIRecordTypes lists the structs reachable from C ABI signatures, with
// every member type before the struct that contains it.
func cABIRecordTypes(functions []Function) []Type {
	var roots []Type
	for _, function := range functions {
		if !function.ExportC {
			continue
		}
		roots = append(roots, function.Result)
		for _, parameter := range function.Parameters {
			roots = append(roots, parameter.Type)
		}
	}
	slices.Sort(roots)
	seen := map[Type]bool{}
	var ordered []Type
	var visit func(Type)
	visit = func(t Type) {
		if _, element, array := NativeStructArrayShape(t); array {
			t = element
		}
		if seen[t] {
			return
		}
		seen[t] = true
		if fields, ok := NativeStructFields(t); ok {
			for _, field := range fields {
				visit(field.Type)
			}
			ordered = append(ordered, t)
		}
	}
	for _, root := range roots {
		visit(root)
	}
	return ordered
}

// validateCABIStructs keeps C struct names unique in the generated header.
// Two independently declared structs cannot share one C tag, and a struct
// name cannot also be an exported function.
func validateCABIStructs(module Module) error {
	names := map[string]Type{}
	for _, typ := range cABIRecordTypes(module.Functions) {
		name := cABIStructName(typ)
		if previous, exists := names[name]; exists && previous != typ {
			return fmt.Errorf("C ABI struct name %s is used by two distinct struct declarations", name)
		}
		names[name] = typ
	}
	for _, function := range module.Functions {
		if _, exists := names[cABIExportSymbol(function)]; function.ExportC && exists {
			return fmt.Errorf("C ABI export %s conflicts with a struct of the same name", cABIExportSymbol(function))
		}
	}
	return nil
}

func cABIMemberDeclaration(field RecordField) string {
	member, suffix := field.Type, ""
	if dimensions, element, array := NativeStructArrayShape(member); array {
		member = element
		for _, n := range dimensions {
			suffix += fmt.Sprintf("[%d]", n)
		}
	}
	typ, _ := cABIType(member)
	return fmt.Sprintf("  %s %s%s;\n", typ, field.Name, suffix)
}

func cABIStructDefinition(typ Type) string {
	var body strings.Builder
	name := cABIStructName(typ)
	fmt.Fprintf(&body, "typedef struct %s {\n", name)
	fields, _ := NativeStructFields(typ)
	for _, field := range fields {
		body.WriteString(cABIMemberDeclaration(field))
	}
	fmt.Fprintf(&body, "} %s;\n", name)
	// Identical definitions from separately generated headers share a guard.
	// A different definition under the same name is a C redefinition error.
	guard := fmt.Sprintf("KIR_CABI_STRUCT_%s_%X_H_", strings.ToUpper(name), sha256.Sum256([]byte(body.String())))
	return "#ifndef " + guard + "\n#define " + guard + "\n" + body.String() + "#endif\n"
}

// cppCABIStructPrelude declares the C ABI structs at global scope for the
// native C++ library header and implementation, with the C header's guards.
func cppCABIStructPrelude(functions []Function) string {
	types := cABIRecordTypes(functions)
	if len(types) == 0 {
		return ""
	}
	var out strings.Builder
	out.WriteString("#include <stdbool.h>\n#include <stdint.h>\n")
	for _, typ := range types {
		out.WriteString(cABIStructDefinition(typ))
	}
	return out.String()
}

func cABIRecordDeclarations(functions []Function) string {
	var declarations strings.Builder
	for _, typ := range cABIRecordTypes(functions) {
		declarations.WriteString(cABIStructDefinition(typ))
	}
	var aliases []string
	for _, function := range functions {
		if !function.ExportC {
			continue
		}
		symbol := cABIExportSymbol(function)
		if isNativeStruct(function.Result) {
			alias, _ := cABIResultType(function, symbol)
			aliases = append(aliases, fmt.Sprintf("typedef %s %s;\n", cABIStructName(function.Result), alias))
		}
		for index, parameter := range function.Parameters {
			if isNativeStruct(parameter.Type) {
				alias, _ := cABIParameterType(function, symbol, index)
				aliases = append(aliases, fmt.Sprintf("typedef %s %s;\n", cABIStructName(parameter.Type), alias))
			}
		}
	}
	slices.Sort(aliases)
	declarations.WriteString(strings.Join(aliases, ""))
	return declarations.String()
}

func cppCABIRecordTransfer(typ Type, value string, toC bool) string {
	if isNativeStruct(typ) {
		if toC {
			return "::std::bit_cast<::" + cABIStructName(typ) + ">(" + value + ")"
		}
		return "::std::bit_cast<" + cppNativeStructName(typ) + ">(" + value + ")"
	}
	return value
}

// The C declaration and the private native struct have the same member
// types in the same order, so they are layout-compatible standard-layout
// types. The assertions check that property on the target before the
// wrappers copy object representations between them.
func cppCABILayoutAssertions(typ Type) string {
	var out strings.Builder
	c, native := cABIStructName(typ), cppNativeStructName(typ)
	fmt.Fprintf(&out, "static_assert(std::is_standard_layout_v<%s> && std::is_trivially_copyable_v<%s> &&\n", c, c)
	fmt.Fprintf(&out, "              std::is_standard_layout_v<%s> && std::is_trivially_copyable_v<%s>, \"C ABI struct %s must be a trivial standard-layout type\");\n", native, native, c)
	fmt.Fprintf(&out, "static_assert(sizeof(%s) == sizeof(%s) && alignof(%s) == alignof(%s), \"C ABI struct %s layout\");\n", c, native, c, native, c)
	fields, _ := NativeStructFields(typ)
	for _, field := range fields {
		fmt.Fprintf(&out, "static_assert(offsetof(%s, %s) == offsetof(%s, %s) && sizeof(%s::%s) == sizeof(%s::%s), \"C ABI member %s.%s\");\n",
			c, field.Name, native, field.Name, c, field.Name, native, field.Name, c, field.Name)
	}
	return out.String()
}

func emitCPPCABIRecords(module Module, private Module) []byte {
	types := cABIRecordTypes(module.Functions)
	if len(types) == 0 {
		return nil
	}
	var output strings.Builder
	output.WriteString("\n#include <bit>\n#include <cstddef>\n#include <stdbool.h>\n#include <stdint.h>\n#include <type_traits>\n" + cABIRecordDeclarations(module.Functions))
	for _, typ := range types {
		output.WriteString(cppCABILayoutAssertions(typ))
	}
	for index, function := range module.Functions {
		if !function.ExportC || !cABIUsesRecord(function) {
			continue
		}
		name := cABIExportSymbol(function)
		result, _ := cABIResultType(function, name)
		params, args := make([]string, len(function.Parameters)), make([]string, len(function.Parameters))
		for i, parameter := range function.Parameters {
			typ, _ := cABIParameterType(function, name, i)
			arg := fmt.Sprintf("p%d", i)
			params[i] = typ + " " + arg
			args[i] = cppCABIRecordTransfer(parameter.Type, arg, false)
		}
		attribute := ""
		if function.MustUseResult {
			output.WriteString("// @must_use\n")
			attribute = "[[nodiscard]] "
		}
		fmt.Fprintf(&output, "extern \"C\" %s%s %s(%s) noexcept {\n  ", attribute, result, name, strings.Join(params, ", "))
		call := "::" + private.Functions[index].Symbol + "(" + strings.Join(args, ", ") + ")"
		if function.Result != TypeVoid {
			output.WriteString("return ")
		}
		output.WriteString(cppCABIRecordTransfer(function.Result, call, true) + ";\n}\n")
	}
	return []byte(output.String())
}
