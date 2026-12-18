package kirbridge

import (
	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

func (a *adapter) callableType(ref ast.TypeRef, active map[identity]bool) (kir.Type, error) {
	shape := ref
	shape.Name, shape.Return, shape.Parameters = "boolean", nil, nil
	if _, err := scalar(shape); err != nil {
		return "", err
	}
	if ref.Variadic || ref.Go || ref.GoInterface || len(ref.GoResults) != 0 {
		return "", unsupported(ref, "only fixed-arity native function values are connected")
	}
	params := make([]kir.Type, len(ref.Parameters))
	for i, p := range ref.Parameters {
		typ, err := a.resolveValueType(p, active)
		if err != nil {
			return "", err
		}
		params[i] = typ
	}
	var result kir.Type
	var err error
	if ref.Return.Name == "void" {
		result, err = a.functionResult(*ref.Return)
	} else {
		result, err = a.resolveValueType(*ref.Return, active)
	}
	if err != nil {
		return "", err
	}
	typ := kir.FunctionType(params, result)
	if _, _, ok := kir.FunctionInfo(typ); !ok {
		return "", unsupported(ref, "function values require concrete value signatures")
	}
	return typ, nil
}

func functionReference(f kir.Function) kir.Expression {
	params := make([]kir.Type, len(f.Parameters))
	for i, p := range f.Parameters {
		params[i] = p.Type
	}
	return kir.Expression{Op: "function-ref", Target: f.Symbol, Type: kir.FunctionType(params, f.Result)}
}

func (a *adapter) valueCall(node *ast.CallExpr) (kir.Expression, error) {
	callee, err := a.expression(node.Callee)
	if err != nil {
		return kir.Expression{}, err
	}
	params, result, ok := kir.FunctionInfo(callee.Type)
	if !ok || len(params) != len(node.Arguments) {
		return kir.Expression{}, unsupported(node, "callable signature metadata is incomplete")
	}
	e := kir.Expression{Op: "indirect-call", Type: result, Arguments: []kir.Expression{callee}}
	for i, arg := range node.Arguments {
		value, err := a.expressionExpected(arg, params[i])
		if err != nil {
			return kir.Expression{}, err
		}
		e.Arguments = append(e.Arguments, value)
	}
	return e, nil
}
