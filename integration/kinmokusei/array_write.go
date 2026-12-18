package kirbridge

import (
	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

func (a *adapter) arrayWrite(index *ast.IndexExpr, operator string, right ast.Expression) (kir.Statement, error) {
	if mixedWritePath(index) {
		return a.valueWrite(index, operator, right)
	}
	if !index.Assignable {
		return kir.Statement{}, unsupported(index, "array element must be assignable")
	}
	var path []*ast.IndexExpr
	var base ast.Expression = index
	for {
		next, ok := base.(*ast.IndexExpr)
		if !ok {
			break
		}
		path = append(path, next)
		base = next.Object
	}
	id, ok := base.(*ast.IdentifierExpr)
	if !ok {
		return kir.Statement{}, unsupported(index, "array write requires an identifier base")
	}
	b, ok := a.bindings[key(id.ResolvedDeclaration)]
	_, _, array := kir.ArrayInfo(b.typ)
	if !ok || !array {
		return kir.Statement{}, unsupported(index, "array write lacks checked binding identity")
	}
	// The frontend decides element assignability. A const binding prevents
	// rebinding the array but may still permit element writes under its rules.
	element := b.typ
	var indices []kir.Expression
	for j := len(path) - 1; j >= 0; j-- {
		_, next, ok := kir.ArrayInfo(element)
		if !ok {
			return kir.Statement{}, unsupported(index, "array write path exceeds its rank")
		}
		i, err := a.expressionExpected(path[j].Index, "")
		if err != nil {
			return kir.Statement{}, err
		}
		indices = append(indices, i)
		element = next
	}
	var err error
	expected := element
	if operator == "<<=" || operator == ">>=" {
		expected = ""
	}
	value := kir.Expression{Op: "constant", Type: kir.TypeConstInt, Value: "1"}
	if right != nil {
		value, err = a.expressionExpected(right, expected)
		if err != nil {
			return kir.Statement{}, err
		}
	}
	statement := kir.Statement{Op: "array-set", Name: b.name, Type: b.typ, Value: &value}
	if len(indices) == 1 {
		statement.Index = &indices[0]
	} else {
		statement.Indices = indices
	}
	if operator != "=" {
		op := compoundOperator(operator)
		if op == "" || integerWidths[element] == 0 {
			return kir.Statement{}, unsupported(index, "array update requires a fixed-width integer element")
		}
		statement.Op, statement.Operator = "array-update", op
	}
	return statement, nil
}
