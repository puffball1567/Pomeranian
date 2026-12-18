package kirbridge

import (
	"fmt"
	"path/filepath"

	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/kinmokusei/internal/compiler"
	"github.com/puffball1567/pomeranian/kir"
)

// CheckAndLowerLibrary selects explicit exports from the requested root files.
// Dependency exports remain internal implementation details. Unlike executable
// lowering this path does not require or invent an entry function.
func CheckAndLowerLibrary(paths []string) (kir.Module, error) {
	if len(paths) == 0 {
		return kir.Module{}, fmt.Errorf("library source files are required")
	}
	checked, err := compiler.CheckFiles(paths)
	if err != nil {
		return kir.Module{}, err
	}
	if len(checked.Diagnostics) != 0 {
		return kir.Module{}, fmt.Errorf("frontend: %v", checked.Diagnostics)
	}
	return lowerLibrary(checked.Program, paths)
}

func lowerLibrary(program *ast.Program, paths []string) (kir.Module, error) {
	if program == nil {
		return kir.Module{}, fmt.Errorf("missing checked program")
	}
	if err := checkLinkedExports(program); err != nil {
		return kir.Module{}, err
	}
	roots := map[string]bool{}
	for _, path := range paths {
		absolute, err := filepath.Abs(path)
		if err != nil {
			return kir.Module{}, err
		}
		roots[filepath.Clean(absolute)] = true
	}
	declarations := map[identity]ast.Declaration{}
	for _, declaration := range program.Declarations {
		_, span := ast.DeclarationBinding(declaration)
		declarations[key(span)] = declaration
	}
	exports := map[identity]string{}
	for _, directive := range program.Exports {
		absolute, err := filepath.Abs(directive.Span.Path)
		if err != nil {
			return kir.Module{}, err
		}
		if !roots[filepath.Clean(absolute)] {
			continue
		}
		for _, selected := range directive.Names {
			id := key(selected.ResolvedDeclaration)
			function, err := callableDeclaration(declarations[id])
			if err != nil {
				return kir.Module{}, exportMetadataError(selected.NameSpan, "library exports currently require functions or const-arrow functions")
			}
			if len(function.TypeParameters) != 0 {
				return kir.Module{}, unsupported(function, "library generic exports require a concrete scalar wrapper")
			}
			// Do not erase nominal public types into unrelated target primitives.
			// Named types, records, arrays and callbacks need a public type contract.
			for _, parameter := range function.Parameters {
				if _, err := scalar(parameter.Type); err != nil {
					return kir.Module{}, unsupported(function, "library public parameters require builtin fixed-width scalars; public type contracts are not connected")
				}
			}
			result := function.ReturnType
			if result.Name == "void" {
				result.Name = "boolean"
			}
			if _, err := scalar(result); err != nil {
				return kir.Module{}, unsupported(function, "library public results require builtin fixed-width scalars or void; public type contracts are not connected")
			}
			exports[id] = selected.Name
		}
	}
	if len(exports) == 0 {
		return kir.Module{}, fmt.Errorf("library requires at least one explicit root function export; legacy implicit visibility is not a native public API")
	}
	return lowerModule(program, "", exports)
}
