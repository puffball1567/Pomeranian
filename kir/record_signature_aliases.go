package kir

import (
	"fmt"
	"strings"
)

// cppRecordSignatureAliases keeps a concrete record's template expansion out
// of every function declaration. The aliases name the same C++ types.
func cppRecordSignatureAliases(functions []Function) (map[Type]string, string) {
	aliases := make(map[Type]string)
	seen := make(map[Type]bool)
	var declarations strings.Builder
	var add func(Type)
	add = func(typ Type) {
		if seen[typ] {
			return
		}
		seen[typ] = true
		fields, record := recordFields(typ)
		_, element, array := ArrayInfo(typ)
		if !record && !array || strings.Contains(string(typ), "parameter:") {
			return
		}
		for _, field := range fields {
			add(field.Type)
		}
		if array {
			add(element)
		}
		declaration, usesAlias := cppRecordAliasDeclaration(typ, aliases)
		// A parent that embeds an alias must also retain the compact spelling
		// when used in a signature, even if its shortened declaration fits.
		if !usesAlias && (array || len(declaration) <= 240) {
			return
		}
		name := fmt.Sprintf("signature_record_%d", len(aliases))
		aliases[typ] = "kir_records::" + name
		fmt.Fprintf(&declarations, "using %s = %s;\n", name, declaration)
	}
	for _, function := range functions {
		if len(function.TypeParameters) != 0 {
			continue
		}
		add(function.Result)
		for _, parameter := range function.Parameters {
			if parameter.CPPAlias == "" {
				add(parameter.Type)
			}
		}
	}
	if declarations.Len() == 0 {
		return aliases, ""
	}
	return aliases, "namespace kir_records {\n" + declarations.String() + "}\n"
}

func cppRecordAliasDeclaration(typ Type, aliases map[Type]string) (string, bool) {
	if alias := aliases[typ]; alias != "" {
		return alias, true
	}
	if fields, ok := recordFields(typ); ok && len(fields) != 0 {
		arguments := make([]string, len(fields))
		usesAlias := false
		for i, field := range fields {
			argument, childAlias := cppRecordAliasDeclaration(field.Type, aliases)
			arguments[i] = argument
			usesAlias = usesAlias || childAlias
		}
		return cppRecordTemplate(cppRecordBaseName(typ), arguments), usesAlias
	}
	if count, element, ok := ArrayInfo(typ); ok {
		item, usesAlias := cppRecordAliasDeclaration(element, aliases)
		return fmt.Sprintf("std::array<%s, %d>", item, count), usesAlias
	}
	return cppType(typ), false
}
