package kirbridge

import (
	"fmt"

	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

// attachCABIExports preserves the frontend's explicit export c("symbol")
// mapping. Source validation owns type eligibility; KIR validates the stable
// symbol spelling, ownership and collision rules.
func (a *adapter) attachCABIExports(program *ast.Program, module *kir.Module) error {
	type selection struct {
		declaration  identity
		name, symbol string
	}
	selected := make(map[identity]selection)
	for _, raw := range program.Declarations {
		switch d := raw.(type) {
		case *ast.FunctionDecl:
			if d.CABIExport {
				selected[key(d.NameSpan)] = selection{key(d.NameSpan), d.Name, d.CABISymbol}
			}
		case *ast.CABIExportDecl:
			if len(d.Names) != len(d.Symbols) || len(d.Names) != len(d.NameSpans) || len(d.Names) != len(d.ResolvedDeclarations) {
				return fmt.Errorf("KIR frontend bridge: incomplete C ABI declaration metadata")
			}
			for i, name := range d.Names {
				selected[key(d.NameSpans[i])] = selection{key(d.ResolvedDeclarations[i]), name, d.Symbols[i]}
			}
		}
	}
	bySymbol := make(map[string]int, len(module.Functions))
	for index, function := range module.Functions {
		bySymbol[function.Symbol] = index
	}
	seen := make(map[identity]bool)
	for _, exported := range program.CABIExports {
		at := key(exported.NameSpan)
		s, ok := selected[at]
		if !ok || s.name != exported.Name || s.symbol != exported.Symbol {
			return fmt.Errorf("KIR frontend bridge: C ABI export %q has inconsistent checked declaration metadata", exported.Name)
		}
		lowered, ok := a.functions[s.declaration]
		if !ok || lowered.Name != exported.Name || seen[s.declaration] {
			return fmt.Errorf("KIR frontend bridge: C ABI export %q has no unique lowered declaration", exported.Name)
		}
		index, ok := bySymbol[lowered.Symbol]
		if !ok {
			return fmt.Errorf("KIR frontend bridge: missing C ABI lowered symbol")
		}
		function := &module.Functions[index]
		if len(exported.Parameters) != len(function.Parameters) {
			return fmt.Errorf("KIR frontend bridge: C ABI parameter metadata mismatch")
		}
		for i, parameter := range exported.Parameters {
			typ, err := a.valueType(parameter.Type)
			if err != nil || typ != function.Parameters[i].Type {
				return fmt.Errorf("KIR frontend bridge: C ABI parameter metadata mismatch")
			}
		}
		result, err := a.functionResult(exported.ReturnType)
		if err != nil || result != function.Result {
			return fmt.Errorf("KIR frontend bridge: C ABI result metadata mismatch")
		}
		function.ExportC = true
		function.ExportSymbol = exported.Symbol
		seen[s.declaration] = true
		delete(selected, at)
	}
	if len(selected) != 0 {
		return fmt.Errorf("KIR frontend bridge: missing checked C ABI export metadata")
	}
	return nil
}
