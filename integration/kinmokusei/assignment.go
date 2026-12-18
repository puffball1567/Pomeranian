package kirbridge

import (
	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

// Only scalar identifiers are admitted here. Reading that target has no side
// effects; a single binary expression reads its old value, evaluates the RHS
// once, then stores the result. General lvalues need separate address/evaluation
// staging and must not be expanded by duplicating their source expression.
func (a *adapter) assignmentBinding(target ast.Expression) (binding, error) {
	id, ok := target.(*ast.IdentifierExpr)
	if !ok {
		return binding{}, unsupported(target, "only identifier assignment is connected")
	}
	b, ok := a.bindings[key(id.ResolvedDeclaration)]
	if !ok {
		return binding{}, unsupported(id, "unresolved assignment identity")
	}
	if b.readOnly {
		return binding{}, unsupported(id, "cannot assign to a const binding")
	}
	return b, nil
}

func (a *adapter) assignment(target ast.Expression, operator string, right kir.Expression) (kir.Statement, error) {
	b, err := a.assignmentBinding(target)
	if err != nil {
		return kir.Statement{}, err
	}
	if operator != "=" {
		op := compoundOperator(operator)
		if op == "" || integerWidths[b.typ] == 0 {
			return kir.Statement{}, unsupported(target, "only integer compound updates are connected")
		}
		left := kir.Expression{Op: "variable", Name: b.name, Type: b.typ}
		right = kir.Expression{Op: "binary", Type: b.typ, Operator: op, Arguments: []kir.Expression{left, right}}
	}
	return kir.Statement{Op: "assign", Name: b.name, Type: b.typ, Value: &right}, nil
}

func compoundOperator(operator string) string {
	return map[string]string{"+=": "+", "-=": "-", "*=": "*", "/=": "/", "%=": "%", "&=": "&", "|=": "|", "^=": "^", "&^=": "&^", "<<=": "<<", ">>=": ">>"}[operator]
}
