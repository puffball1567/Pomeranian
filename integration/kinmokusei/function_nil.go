package kirbridge

import (
	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

func nilLiteral(raw ast.Expression) bool {
	literal, ok := raw.(*ast.LiteralExpr)
	return ok && (literal.Kind == ast.NullLiteral || literal.Kind == ast.NilLiteral)
}

func typedFunctionNil(node ast.Node, typ kir.Type) (kir.Expression, error) {
	if _, _, ok := kir.FunctionInfo(typ); !ok {
		return kir.Expression{}, unsupported(node, "null requires a checked concrete function-value context")
	}
	return kir.Expression{Op: "function-nil", Type: typ}, nil
}

func (a *adapter) functionNilComparison(node *ast.BinaryExpr) (kir.Expression, error) {
	raw := node.Left
	if nilLiteral(raw) {
		raw = node.Right
	}
	value, err := a.expression(raw)
	if err != nil {
		return kir.Expression{}, err
	}
	if _, _, ok := kir.FunctionInfo(value.Type); !ok {
		return kir.Expression{}, unsupported(node, "null comparison is connected only for function values")
	}
	e := kir.Expression{Op: "function-isnil", Type: kir.TypeBool, Arguments: []kir.Expression{value}}
	switch node.Operator {
	case "==", "===":
		return e, nil
	case "!=", "!==":
		return kir.Expression{Op: "unary", Type: kir.TypeBool, Operator: "!", Arguments: []kir.Expression{e}}, nil
	default:
		return kir.Expression{}, unsupported(node, "function null comparison requires equality or inequality")
	}
}
