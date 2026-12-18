package cppbindings

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

type Selection struct{ Name, Alias string }
type Import struct {
	Library string
	Names   []Selection
}

// Resolve plans named imports in source order. It performs no filesystem,
// compiler, linker or network operations. Existing names are reserved by the
// caller; duplicate local aliases are rejected even for the same declaration.
func (c *Catalog) Resolve(imports []Import, existing []string) ([]kir.Function, error) {
	if c == nil {
		return nil, fmt.Errorf("C++ binding catalog is missing")
	}
	used := make(map[string]bool)
	for _, name := range existing {
		used[name] = true
	}
	var result []kir.Function
	for _, imp := range imports {
		entries, ok := c.libraries[imp.Library]
		if !ok {
			return nil, fmt.Errorf("unknown C++ library %q", imp.Library)
		}
		if len(imp.Names) == 0 {
			return nil, fmt.Errorf("empty C++ named import")
		}
		for _, selection := range imp.Names {
			f, ok := entries[selection.Name]
			if !ok {
				return nil, fmt.Errorf("unknown C++ binding %s/%s", imp.Library, selection.Name)
			}
			name := selection.Alias
			if name == "" {
				name = selection.Name
			}
			if !sourceName(name) || used[name] {
				return nil, fmt.Errorf("invalid or conflicting C++ import alias %q", name)
			}
			if len(result) == MaxFunctions {
				return nil, fmt.Errorf("C++ imports exceed 256 functions")
			}
			used[name] = true
			f.Name = name
			f.Symbol = fmt.Sprintf("cpp_import_%d", len(result))
			f.Parameters = append([]kir.Value(nil), f.Parameters...)
			contract := *f.ForeignCPP
			contract.ParameterPassing = append([]string(nil), contract.ParameterPassing...)
			contract.OutputFields = append([]string(nil), contract.OutputFields...)
			contract.OutputPassing = append([]string(nil), contract.OutputPassing...)
			contract.NativeArgumentOrder = append([]int(nil), contract.NativeArgumentOrder...)
			contract.TemplateArguments = append([]kir.Type(nil), contract.TemplateArguments...)
			contract.TemplateSpecialization = append([]kir.ForeignTemplateArgument(nil), contract.TemplateSpecialization...)
			f.ForeignCPP = &contract
			result = append(result, f)
		}
	}
	if err := validateFunctions(result); err != nil {
		return nil, err
	}
	return result, nil
}

func sourceName(s string) bool {
	if s == "" {
		return false
	}
	for i, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' || i > 0 && c >= '0' && c <= '9') {
			return false
		}
	}
	reserved := " trap null type function return void let const if else true false while for do switch case default break continue import export declare bool boolean string int int8 int16 int32 int64 uint uint8 uint16 uint32 uint64 byte uintptr intptr "
	return !strings.Contains(reserved, " "+s+" ")
}
func libraryName(s string) bool {
	if s == "" || len(s) > 256 {
		return false
	}
	for _, part := range strings.Split(s, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
		for _, c := range part {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.') {
				return false
			}
		}
	}
	return true
}
