package kir

import (
	"fmt"
	"math/big"
	"strings"
)

// Fixed array elements keep their address for the lifetime of the root.
// The array validators check literal bounds. A runtime index is checked
// when the binding is created and never evaluated again for that binding.
func cppAliasRoot(e Expression) (string, bool) {
	for {
		switch e.Op {
		case "variable":
			return e.Name, len(e.Arguments) == 0
		case "native-struct-read":
			// Inline C arrays have no std::array object to reference. A
			// complete element access uses native-struct-array-read instead.
			if len(e.Arguments) != 1 || isArray(e.Type) {
				return "", false
			}
		case "array-index", "native-struct-array-read", "native-struct-array-ref":
			if len(e.Arguments) == 0 || len(e.Arguments) == 1 && e.Op != "native-struct-array-ref" {
				return "", false
			}
			if e.Op == "array-index" {
				if n, _, ok := ArrayInfo(e.Arguments[0].Type); !ok || n == 0 {
					return "", false
				}
			}
			for _, index := range e.Arguments[1:] {
				if !isInteger(index.Type) {
					return "", false
				}
			}
		default:
			return "", false
		}
		e = e.Arguments[0]
	}
}

// Only inspect storage selectors, never the calls inside an index.
func cppAliasNeedsSelection(e Expression) bool {
	for e.Op != "variable" {
		for _, i := range e.Arguments[1:] {
			if i.Op != "constant" {
				return true
			}
		}
		e = e.Arguments[0]
	}
	return false
}

func cppCallSelectsStorage(e Expression, callee Function) bool {
	for i, p := range callee.Parameters {
		arg := &e.Arguments[i]
		if p.CPPAlias == "" || cppAliasPrvalue(*arg) {
			continue
		}
		// Even a constant member path needs its enclosing temporary.
		if p.cppArgumentTemporaryRoot(arg) != nil || cppAliasNeedsSelection(*arg) {
			return true
		}
	}
	return false
}

// Render a checked lvalue directly. The normal read emitter can materialize
// a copy for nested indexing, which cannot be used as an alias target.
func emitCPPAliasStorage(e Expression, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	root, ok := cppAliasRoot(e)
	if !ok || bindings[root] == "" {
		return "", fmt.Errorf("native alias requires a live storage path")
	}
	if e.Op == "variable" {
		return bindings[root], nil
	}
	if cppAliasNeedsSelection(e) {
		return emitCPPNativeStructPath(e, true, func(child Expression) (string, error) {
			return emitCPPExpressionWithEffects(child, bindings, functions, effects)
		})
	}
	var path []Expression
	for e.Op != "variable" {
		path = append(path, e)
		e = e.Arguments[0]
	}
	var b strings.Builder
	b.WriteString("(" + bindings[root] + ")")
	for i := len(path) - 1; i >= 0; i-- {
		step := path[i]
		if step.Op != "array-index" {
			b.WriteString("." + step.Name)
		}
		for _, index := range step.Arguments[1:] {
			position, ok := new(big.Int).SetString(index.Value, 0)
			if !ok || !position.IsUint64() {
				return "", fmt.Errorf("invalid fixed slot in native alias")
			}
			b.WriteString("[" + position.String() + "]")
		}
	}
	return b.String(), nil
}

func emitCPPCallOperand(e Expression, i int, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	if cppBorrowStringElement(e, i) {
		arg := e.Arguments[i]
		index, err := emitCPPExpressionWithEffects(arg.Arguments[1], bindings, functions, effects)
		if err != nil {
			return "", err
		}
		return "kir_array_at(" + bindings[arg.Arguments[0].Name] + ", " + index + ")", nil
	}
	if e.Op == "call" && functions[e.Target].Parameters[i].CPPAlias != "" {
		arg := e.Arguments[i]
		if cppAliasPrvalue(arg) {
			return emitCPPAliasTemporary(arg, bindings, functions, effects)
		}
		return emitCPPAliasStorage(arg, bindings, functions, effects)
	}
	return emitCPPSubexpression(e.Arguments[i], bindings, functions, effects, cppBitwiseChain(e, e.Arguments[i]))
}
