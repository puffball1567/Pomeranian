package kirbridge

import (
	"go/constant"
	"go/token"

	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

func (a *adapter) minMaxCall(node *ast.CallExpr) (kir.Expression, error) {
	if len(node.Arguments) == 0 || node.Expanded || len(node.TypeArguments) != 0 || len(node.ResolvedTypeArguments) != 0 {
		return kir.Expression{}, unsupported(node, "min/max requires one or more ordinary operands")
	}
	e := kir.Expression{Op: "minmax", Type: kir.TypeConstInt, Operator: "min"}
	if node.Builtin == ast.MaxCall {
		e.Operator = "max"
	}
	allConstant := true
	for _, raw := range node.Arguments {
		value, err := a.expression(raw)
		if err != nil {
			return kir.Expression{}, err
		}
		if value.Type != kir.TypeConstInt {
			if integerWidths[value.Type] == 0 || e.Type != kir.TypeConstInt && e.Type != value.Type {
				return kir.Expression{}, unsupported(node, "min/max requires a common fixed-width integer type")
			}
			e.Type = value.Type
		}
		allConstant = allConstant && value.Op == "constant"
		e.Arguments = append(e.Arguments, value)
	}
	if allConstant {
		best := constantValue(e.Arguments[0])
		op := token.LSS
		if e.Operator == "max" {
			op = token.GTR
		}
		for _, arg := range e.Arguments {
			v := constantValue(arg)
			// Check every operand, not just the selected extremum.
			if _, err := typedConstant(node, v, e.Type); err != nil {
				return kir.Expression{}, err
			}
			if constant.Compare(v, op, best) {
				best = v
			}
		}
		return typedConstant(node, best, e.Type)
	}
	if e.Type != kir.TypeConstInt {
		return contextualize(node, e, e.Type)
	}
	return e, nil // A surrounding fixed-width context may resolve runtime shifts.
}
