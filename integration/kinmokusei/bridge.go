// Package kirbridge connects the existing checked Kinmokusei AST to KIR.
// This integration module deliberately lives in the frontend's Go namespace:
// its AST is currently internal, not a stable public dependency contract.
package kirbridge

import (
	"fmt"

	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/kinmokusei/internal/compiler"
	"github.com/puffball1567/kinmokusei/internal/source"
	"github.com/puffball1567/pomeranian/kir"
)

// CheckAndLower never emits or reparses Go. Diagnostics from the real
// frontend stop the pipeline before this adapter or either backend runs.
func CheckAndLower(paths []string, entry string) (kir.Module, error) {
	if len(paths) == 0 || entry == "" {
		return kir.Module{}, fmt.Errorf("source files and entry name are required")
	}
	checked, err := compiler.CheckFiles(paths)
	if err != nil {
		return kir.Module{}, err
	}
	if len(checked.Diagnostics) != 0 {
		return kir.Module{}, fmt.Errorf("frontend: %v", checked.Diagnostics)
	}
	if err := checkRootEntry(checked.Program, paths, entry); err != nil {
		return kir.Module{}, err
	}
	return lower(checked.Program, entry)
}

type identity struct {
	path   string
	offset int
}

func key(span source.Span) identity { return identity{span.Path, span.Start.Offset} }

type binding struct {
	name     string
	typ      kir.Type
	readOnly bool
	constant *kir.Expression
}
type adapter struct {
	aliases        map[identity]*ast.TypeDecl
	enums          map[identity]*ast.EnumDecl
	enumMembers    map[identity]enumValue
	work           []functionWork
	module         *kir.Module
	functions      map[identity]kir.Function
	methods        map[identity]kir.Function
	bindings       map[identity]binding
	generics       map[identity]*ast.FunctionDecl
	instances      map[string]kir.Function
	typeBindings   map[string]kir.Type
	localFunctions map[identity]kir.Function
	ancestry       map[identity]string
	aliasDepth     int
	globals        map[identity]*ast.VariableDecl
	globalValues   map[identity]kir.Expression
	globalActive   map[identity]bool
	next           int
	result         kir.Type
}

func unsupported(node ast.Node, detail string) error {
	s := node.GetSpan()
	return fmt.Errorf("%s:%d:%d: KIR frontend bridge: %s", s.Path, s.Start.Line, s.Start.Column, detail)
}

func lower(program *ast.Program, entry string) (kir.Module, error) {
	return lowerModule(program, entry, nil)
}

func lowerModule(program *ast.Program, entry string, exports map[identity]string) (kir.Module, error) {
	if program == nil {
		return kir.Module{}, fmt.Errorf("missing checked program")
	}
	if err := checkLinkedImports(program); err != nil {
		return kir.Module{}, err
	}
	if err := checkLinkedExports(program); err != nil {
		return kir.Module{}, err
	}
	if program.UsesTasks || program.UsesExceptions {
		return kir.Module{}, fmt.Errorf("KIR frontend bridge: tasks and exceptions are not connected")
	}
	m := kir.Module{Version: kir.Version, Name: "frontend"}
	m.Library = exports != nil
	a := adapter{functions: map[identity]kir.Function{}, aliases: map[identity]*ast.TypeDecl{}, generics: map[identity]*ast.FunctionDecl{}, instances: map[string]kir.Function{}, module: &m}
	for _, raw := range program.Declarations {
		if alias, ok := raw.(*ast.TypeDecl); ok {
			a.aliases[key(alias.NameSpan)] = alias
		}
	}
	if err := a.collectEnums(program); err != nil {
		return kir.Module{}, err
	}
	a.collectGlobalConstants(program)
	for _, raw := range program.Declarations {
		if _, ok := raw.(*ast.CABIExportDecl); ok {
			continue // The checked positional mapping is consumed after lowering.
		}
		if _, ok := raw.(*ast.EnumDecl); ok {
			continue
		}
		if _, ok := raw.(*ast.MethodDecl); ok {
			continue // Register concrete receivers after ordinary function names.
		}
		if variable, ok := raw.(*ast.VariableDecl); ok && a.globals[key(variable.NameSpan)] != nil {
			continue // Resolve all constant dependencies after registering signatures.
		}
		if constraint, ok := raw.(*ast.InterfaceDecl); ok && constraint.Constraint {
			// Constraints are checked compile-time declarations. Concrete
			// specializations do not need a runtime interface representation.
			continue
		}
		if alias, ok := raw.(*ast.TypeDecl); ok {
			if !alias.Alias {
				if _, err := a.definedScalar(alias, map[identity]bool{key(alias.NameSpan): true}); err != nil {
					return kir.Module{}, err
				}
				continue
			}
			if len(alias.TypeParameters) != 0 {
				continue // The frontend checks the declaration; uses supply concrete types.
			}
			if _, err := a.valueType(alias.Underlying); err != nil {
				return kir.Module{}, err
			}
			continue
		}
		f, err := callableDeclaration(raw)
		if err != nil {
			return kir.Module{}, err
		}
		if len(f.TypeParameters) != 0 {
			if f.Name == entry {
				return kir.Module{}, unsupported(f, "generic entry requires a concrete wrapper")
			}
			a.generics[key(f.NameSpan)] = f
			continue
		}
		fn, err := a.functionSignature(f, f.Name)
		if err != nil {
			return kir.Module{}, err
		}
		if f.Name == entry {
			fn.ExportC = true
			m.Entry = fn.Symbol
		}
		a.functions[key(f.NameSpan)] = fn
		if name, ok := exports[key(f.NameSpan)]; ok {
			m.Exports = append(m.Exports, kir.Export{Name: name, Symbol: fn.Symbol})
		}
		a.work = append(a.work, functionWork{declaration: f, locals: map[identity]kir.Function{}})
		m.Functions = append(m.Functions, fn)
	}
	if err := a.registerMethods(program); err != nil {
		return kir.Module{}, err
	}
	for _, raw := range program.Declarations {
		if variable, ok := raw.(*ast.VariableDecl); ok && a.globals[key(variable.NameSpan)] != nil {
			if _, err := a.globalConstant(key(variable.NameSpan)); err != nil {
				return kir.Module{}, err
			}
		}
	}
	if err := a.checkEnumInitializers(program); err != nil {
		return kir.Module{}, err
	}
	for i := 0; i < len(a.work); i++ {
		job := a.work[i]
		f := job.declaration
		a.typeBindings, a.localFunctions, a.ancestry = job.types, job.locals, job.ancestry
		a.bindings = map[identity]binding{}
		a.next = 0
		a.result = m.Functions[i].Result
		for p, parameter := range f.Parameters {
			v := m.Functions[i].Parameters[p]
			a.bindings[key(parameter.Span)] = binding{name: v.Name, typ: v.Type}
		}
		if f.Body == nil {
			return kir.Module{}, unsupported(f, "function body is required")
		}
		body, err := a.statements(f.Body.Statements)
		if err != nil {
			return kir.Module{}, err
		}
		m.Functions[i].Body = markUnusedLocals(body)
	}
	if err := a.attachCABIExports(program, &m); err != nil {
		return kir.Module{}, err
	}
	if err := kir.Validate(m); err != nil {
		return kir.Module{}, fmt.Errorf("frontend KIR validation: %w", err)
	}
	return m, nil
}
