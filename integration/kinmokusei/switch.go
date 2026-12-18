package kirbridge

import (
	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

func (a *adapter) switchStatement(node *ast.ValueSwitchStmt) (kir.Statement, error) {
	value, err := a.expression(node.Value)
	if err != nil {
		return kir.Statement{}, err
	}
	if value.Type == kir.TypeConstBool {
		value.Type = kir.TypeBool
	}
	if value.Type != kir.TypeBool && integerWidths[value.Type] == 0 {
		return kir.Statement{}, unsupported(node, "switch subject needs a fixed-width integer or boolean type")
	}
	result := kir.Statement{Op: "switch", Value: &value}
	for _, source := range node.Cases {
		if source.Body == nil {
			return kir.Statement{}, unsupported(&source, "switch case body is required")
		}
		c := kir.SwitchCase{Default: source.Default, Fallthrough: source.FallsThrough}
		for _, raw := range source.Values {
			e, err := a.expressionExpected(raw, value.Type)
			if err != nil {
				return kir.Statement{}, err
			}
			c.Values = append(c.Values, e)
		}
		body := source.Body.Statements
		if c.Fallthrough {
			if len(body) == 0 {
				return kir.Statement{}, unsupported(&source, "missing checked fallthrough")
			}
			jump, ok := body[len(body)-1].(*ast.BranchStmt)
			if !ok || jump.Kind != ast.FallthroughBranch || jump.Label != "" {
				return kir.Statement{}, unsupported(&source, "inconsistent checked fallthrough")
			}
			body = body[:len(body)-1]
		}
		c.Body, err = a.statements(body)
		if err != nil {
			return kir.Statement{}, err
		}
		result.Cases = append(result.Cases, c)
	}
	return result, nil
}
