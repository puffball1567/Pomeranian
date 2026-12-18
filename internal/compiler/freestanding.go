package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"github.com/puffball1567/pomeranian/internal/ownership"
)

// auditFreestandingCore is intentionally narrower than P0. It accepts only
// operations whose standalone Nim module can be assembled without linking the
// Nim system object or any external runtime symbol.
func auditFreestandingCore(fset *token.FileSet, units []*sourcePackage, root *types.Package, manifest *ownership.Manifest) []Diagnostic {
	var diagnostics []Diagnostic
	reject := func(pos token.Pos, format string, args ...any) {
		diagnostics = append(diagnostics, diagnosticAt(fset, pos, "freestanding core "+fmt.Sprintf(format, args...)))
	}
	if manifest != nil {
		diagnostics = append(diagnostics, Diagnostic{Reason: "freestanding core does not support ARC ownership manifests"})
	}
	if len(units) != 1 {
		diagnostics = append(diagnostics, Diagnostic{Reason: "freestanding core does not support imports"})
		return diagnostics
	}
	unit := units[0]
	for _, file := range unit.files {
		for _, declaration := range file.Decls {
			switch declaration := declaration.(type) {
			case *ast.GenDecl:
				if declaration.Tok == token.VAR {
					reject(declaration.Pos(), "does not support package variables; use explicit parameters and results")
				}
				for _, raw := range declaration.Specs {
					typeSpec, ok := raw.(*ast.TypeSpec)
					if !ok {
						continue
					}
					if object := unit.info.Defs[typeSpec.Name]; object != nil && !freestandingValueType(object.Type()) {
						reject(typeSpec.Pos(), "type %s is outside bool, fixed-width integers, fixed arrays, and value structs", typeSpec.Name.Name)
					}
				}
			case *ast.FuncDecl:
				object, _ := unit.info.Defs[declaration.Name].(*types.Func)
				if object == nil {
					continue
				}
				signature := object.Type().(*types.Signature)
				if signature.Recv() != nil {
					reject(declaration.Pos(), "does not support methods")
				}
				if declaration.Name.Name == "init" || declaration.Name.Name == "main" {
					reject(declaration.Pos(), "uses external startup and does not support %s", declaration.Name.Name)
				}
				if signature.Results().Len() > 1 {
					reject(declaration.Pos(), "does not support multiple results")
				}
				for index := 0; index < signature.Params().Len(); index++ {
					if !freestandingValueType(signature.Params().At(index).Type()) {
						reject(declaration.Pos(), "parameter %s has runtime-dependent type %s", signature.Params().At(index).Name(), signature.Params().At(index).Type())
					}
				}
				for index := 0; index < signature.Results().Len(); index++ {
					if !freestandingValueType(signature.Results().At(index).Type()) {
						reject(declaration.Pos(), "result has runtime-dependent type %s", signature.Results().At(index).Type())
					}
				}
			}
		}

		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.FuncLit:
				reject(node.Pos(), "does not support function literals")
			case *ast.IndexExpr:
				array, ok := freestandingArrayType(unit.info.TypeOf(node.X))
				if !ok {
					return true
				}
				value := unit.info.Types[node.Index].Value
				if value == nil {
					reject(node.Index.Pos(), "requires a constant array index")
					return true
				}
				index, exact := constant.Int64Val(constant.ToInt(value))
				if !exact || index < 0 || index >= array.Len() {
					reject(node.Index.Pos(), "array index is outside the statically proven length %d", array.Len())
				}
			case *ast.SliceExpr:
				reject(node.Pos(), "does not support slicing")
			case ast.Expr:
				if typ := unit.info.TypeOf(node); freestandingRuntimeType(typ) {
					reject(node.Pos(), "expression uses runtime-dependent type %s", typ)
				}
			}
			return true
		})
	}

	entry, _ := root.Scope().Lookup("Result").(*types.Func)
	if entry == nil {
		diagnostics = append(diagnostics, Diagnostic{Reason: "freestanding core requires func Result() with one bool or fixed-width integer result"})
	} else {
		signature := entry.Type().(*types.Signature)
		if signature.Recv() != nil || signature.Params().Len() != 0 || signature.Results().Len() != 1 || !freestandingScalarType(signature.Results().At(0).Type()) {
			reject(entry.Pos(), "entry must be func Result() with one bool or fixed-width integer result")
		}
	}
	return diagnostics
}

func freestandingValueType(typ types.Type) bool {
	typ = types.Unalias(typ)
	if named, ok := typ.(*types.Named); ok {
		return freestandingValueType(named.Underlying())
	}
	switch typ := typ.(type) {
	case *types.Basic:
		return typ.Kind() == types.Bool || freestandingIntegerType(typ)
	case *types.Array:
		return freestandingValueType(typ.Elem())
	case *types.Struct:
		for index := 0; index < typ.NumFields(); index++ {
			if !freestandingValueType(typ.Field(index).Type()) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func freestandingScalarType(typ types.Type) bool {
	basic, ok := types.Unalias(typ).Underlying().(*types.Basic)
	return ok && (basic.Kind() == types.Bool || freestandingIntegerType(basic))
}

func freestandingIntegerType(typ types.Type) bool {
	basic, ok := types.Unalias(typ).Underlying().(*types.Basic)
	if !ok || basic.Info()&types.IsInteger == 0 {
		return false
	}
	switch basic.Kind() {
	case types.Int, types.Uint, types.Uintptr, types.UntypedInt, types.UntypedRune:
		return false
	default:
		return true
	}
}

func freestandingRuntimeType(typ types.Type) bool {
	if typ == nil {
		return false
	}
	basic, ok := types.Unalias(typ).Underlying().(*types.Basic)
	if ok {
		return basic.Info()&(types.IsString|types.IsFloat|types.IsComplex) != 0
	}
	switch types.Unalias(typ).Underlying().(type) {
	case *types.Slice, *types.Map, *types.Interface, *types.Pointer, *types.Chan:
		return true
	default:
		return false
	}
}

func freestandingArrayType(typ types.Type) (*types.Array, bool) {
	if typ == nil {
		return nil, false
	}
	array, ok := types.Unalias(typ).Underlying().(*types.Array)
	return array, ok
}
