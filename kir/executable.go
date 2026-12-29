package kir

import (
	"bytes"
	"fmt"
	"strings"
)

// EmitExecutable emits a hosted command that calls the entry and prints
// scalar results. Callable names are private so source functions named
// main or init cannot collide with the host driver.
func EmitExecutable(module Module, backend Backend) ([]byte, error) {
	if module.Library {
		return nil, fmt.Errorf("library modules cannot be emitted as executables")
	}
	if err := Validate(module); err != nil {
		return nil, err
	}
	executable := module
	executable.Functions = append([]Function(nil), module.Functions...)
	entryName := ""
	var entryType Type
	for i := range executable.Functions {
		f := &executable.Functions[i]
		f.Name = fmt.Sprintf("kir_callable_%d", i)
		if f.Symbol == module.Entry {
			entryName = f.Name
			entryType = f.Result
		}
	}
	switch backend {
	case BackendGo:
		code, err := EmitGo(executable, "main")
		if err != nil {
			return nil, err
		}
		if entryType == TypeVoid {
			return append(code, []byte("\nfunc main(){"+entryName+"()}\n")...), nil
		}
		code = bytes.Replace(code, []byte("package main\n"), []byte("package main\nimport kir_console \"fmt\"\n"), 1)
		return append(code, []byte("\nfunc main(){kir_console.Println("+entryName+"())}\n")...), nil
	case BackendCPP:
		// C++ call identities are symbols, not display names. Remap symbols in all
		// calls as well to reserve the native main symbol without rejecting a valid
		// library module that used that symbol.
		symbols := map[string]string{}
		for i, f := range module.Functions {
			name := fmt.Sprintf("kir_executable_%d", i)
			original := f.SourceName
			if original == "" {
				original = f.Name
			}
			if f.SourceFile != "" && isCIdentifier(original) && original[0] != '_' && !strings.Contains(original, "__") {
				name += "_" + original
			}
			symbols[f.Symbol] = name
		}
		executable = renameExecutableSymbols(executable, symbols)
		code, err := emitCPPModule(executable, false)
		if err != nil {
			return nil, err
		}
		expression := executable.Entry + "()"
		if entryType == TypeVoid {
			driver := "\nint main(){" + expression + "; return 0;}\n"
			return appendSourceKoichiroChecks(executable, append(code, driver...))
		}
		format, argument := "%lld", "static_cast<long long>("+expression+")"
		switch entryType {
		case TypeF32:
			format, argument = "%.9g", "static_cast<double>("+expression+")"
		case TypeF64:
			format, argument = "%.17g", expression
		case TypeBool:
			format, argument = "%s", "("+expression+" ? \"true\" : \"false\")"
		case TypeU8, TypeU16, TypeU32, TypeU64:
			format, argument = "%llu", "static_cast<unsigned long long>("+expression+")"
		}
		driver := fmt.Sprintf("\n#include <cstdio>\nint main(){return std::printf(%q,%s)<0 ? 1 : 0;}\n", format+"\n", argument)
		return appendSourceKoichiroChecks(executable, append(code, driver...))
	default:
		return nil, fmt.Errorf("executable output requires go or cpp, got %q", backend)
	}
}

func renameExecutableSymbols(m Module, symbols map[string]string) Module {
	m.Functions = append([]Function(nil), m.Functions...)
	m.Exports = append([]Export(nil), m.Exports...)
	for i := range m.Exports {
		m.Exports[i].Symbol = symbols[m.Exports[i].Symbol]
	}
	var expression func(Expression) Expression
	expression = func(e Expression) Expression {
		e.Arguments = append([]Expression(nil), e.Arguments...)
		for i := range e.Arguments {
			e.Arguments[i] = expression(e.Arguments[i])
		}
		if e.Op == "call" || e.Op == "function-ref" || borrowedArrayAlgorithm(e.Op) {
			e.Target = symbols[e.Target]
		}
		return e
	}
	var statements func([]Statement) []Statement
	statements = func(body []Statement) []Statement {
		body = append([]Statement(nil), body...)
		for i := range body {
			s := &body[i]
			s.KoichiroCalls = append([]string(nil), s.KoichiroCalls...)
			for j, name := range s.KoichiroCalls {
				s.KoichiroCalls[j] = symbols[name]
			}
			*s = mapStatementExpressions(*s, expression)
			s.Then, s.Else, s.Body = statements(s.Then), statements(s.Else), statements(s.Body)
			s.Post = statements(s.Post)
			for j := range s.Cases {
				c := &s.Cases[j]
				c.Body = statements(c.Body)
			}
		}
		return body
	}
	for i := range m.Functions {
		f := &m.Functions[i]
		f.Symbol = symbols[f.Symbol]
		f.Body = statements(f.Body)
	}
	m.Entry = symbols[m.Entry]
	return m
}
