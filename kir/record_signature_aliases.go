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
	add := func(typ Type) {
		if seen[typ] {
			return
		}
		seen[typ] = true
		if !isRecord(typ) || len(cppRecordName(typ)) <= 240 || len(recordTypeParameters(typ)) != 0 {
			return
		}
		name := fmt.Sprintf("signature_record_%d", len(aliases))
		aliases[typ] = "kir_records::" + name
		fmt.Fprintf(&declarations, "using %s = %s;\n", name, cppRecordAliasDeclaration(typ))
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

func cppRecordAliasDeclaration(typ Type) string {
	if fields, ok := RecordInfo(typ); ok && len(fields) != 0 {
		arguments := make([]string, len(fields))
		for i, field := range fields {
			arguments[i] = cppRecordAliasDeclaration(field.Type)
		}
		return cppRecordTemplate(cppRecordBaseName(typ), arguments)
	}
	if count, element, ok := ArrayInfo(typ); ok {
		return fmt.Sprintf("std::array<%s, %d>", cppRecordAliasDeclaration(element), count)
	}
	return cppType(typ)
}
