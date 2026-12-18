package kirbridge

import (
	"fmt"

	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

// A checked body can be lowered repeatedly without mutating its AST. Each
// specialization keeps its own type environment and lifted-function identities.
type functionWork struct {
	declaration *ast.FunctionDecl
	types       map[string]kir.Type
	locals      map[identity]kir.Function
	ancestry    map[identity]string
}

func (a *adapter) lookupFunction(id identity) (kir.Function, bool) {
	if fn, ok := a.localFunctions[id]; ok {
		return fn, true
	}
	fn, ok := a.functions[id]
	return fn, ok
}

func (a *adapter) functionSignature(f *ast.FunctionDecl, name string) (kir.Function, error) {
	result, err := a.functionResult(f.ReturnType)
	if err != nil {
		return kir.Function{}, err
	}
	fn := kir.Function{Name: name, Symbol: fmt.Sprintf("kir_frontend_f%d", len(a.work)), Result: result}
	for i, p := range f.Parameters {
		if p.Variadic {
			return kir.Function{}, unsupported(f, "variadic parameters are not connected")
		}
		typ, err := a.valueType(p.Type)
		if err != nil {
			return kir.Function{}, err
		}
		fn.Parameters = append(fn.Parameters, kir.Value{Name: fmt.Sprintf("p%d", i), Type: typ})
	}
	return fn, nil
}
