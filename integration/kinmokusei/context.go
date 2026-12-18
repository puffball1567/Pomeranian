package kirbridge

import (
	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

func (a *adapter) expressionExpected(raw ast.Expression, expected kir.Type) (kir.Expression, error) {
	if nilLiteral(raw) {
		return typedFunctionNil(raw, expected)
	}
	e, err := a.expression(raw)
	if err != nil {
		return kir.Expression{}, err
	}
	return contextualize(raw, e, expected)
}

// Constant folding precedes contextualization so exact untyped constant
// subexpressions are not narrowed prematurely. Only untyped *runtime* nodes
// acquire a surrounding type. Explicit operand types never change, and shift
// counts never inherit the shifted value's type. No machine width is guessed.
func contextualize(node ast.Node, e kir.Expression, expected kir.Type) (kir.Expression, error) {
	if e.Op == "constant" {
		if e.Type == kir.TypeConstInt && integerWidths[expected] != 0 {
			if _, err := typedConstant(node, constantValue(e), expected); err != nil {
				return kir.Expression{}, err
			}
		}
		return e, nil
	}
	if e.Type == kir.TypeConstInt {
		if integerWidths[expected] == 0 {
			return kir.Expression{}, unsupported(node, "untyped runtime expression needs fixed-width contextual typing")
		}
		e.Type = expected
	}
	contexts := make([]kir.Type, len(e.Arguments))
	switch e.Op {
	case "minmax":
		for i := range contexts {
			contexts[i] = e.Type
		}
	case "unary":
		contexts[0] = e.Type
	case "binary":
		operand := e.Type
		if strings.Contains(" == != < <= > >= ", " "+e.Operator+" ") {
			operand = e.Arguments[0].Type
			if operand == kir.TypeConstInt || operand == kir.TypeConstBool {
				operand = e.Arguments[1].Type
			}
		}
		contexts[0], contexts[1] = operand, operand
		if e.Operator == "<<" || e.Operator == ">>" {
			contexts[1] = ""
		}
	case "convert", "call", "indirect-call", "function-isnil":
		// These nodes supply their own checked target/parameter context while
		// lowering, independently of the type requested by their consumer.
		return e, nil
	case "array-new", "array-index", "array-len", "record-new", "record-field":
		// Element/index contexts are resolved by the array lowering.
		return e, nil
	}
	for i, arg := range e.Arguments {
		resolved, err := contextualize(node, arg, contexts[i])
		if err != nil {
			return kir.Expression{}, err
		}
		e.Arguments[i] = resolved
	}
	return e, nil
}
