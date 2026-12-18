package kirbridge

import (
	"fmt"

	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

func (a *adapter) arrayLiteral(node *ast.ArrayLiteralExpr) (kir.Expression, error) {
	if !node.Fixed || node.ResolvedLength < 0 {
		return kir.Expression{}, unsupported(node, "array literal requires a checked fixed-length type")
	}
	element, err := a.valueType(node.ResolvedElementType)
	if err != nil {
		return kir.Expression{}, err
	}
	e := kir.Expression{Op: "array-new", Type: kir.ArrayType(uint64(node.ResolvedLength), element)}
	for _, raw := range node.Elements {
		value, err := a.expressionExpected(raw, element)
		if err != nil {
			return kir.Expression{}, err
		}
		e.Arguments = append(e.Arguments, value)
	}
	return e, nil
}

func (a *adapter) arrayIndex(node *ast.IndexExpr) (kir.Expression, error) {
	array, err := a.expression(node.Object)
	if err != nil {
		return kir.Expression{}, err
	}
	_, element, ok := kir.ArrayInfo(array.Type)
	if !ok {
		return kir.Expression{}, unsupported(node, "indexing requires a fixed-length scalar array")
	}
	index, err := a.expressionExpected(node.Index, "")
	if err != nil {
		return kir.Expression{}, err
	}
	return kir.Expression{Op: "array-index", Type: element, Arguments: []kir.Expression{array, index}}, nil
}

func (a *adapter) arrayAssignment(node *ast.AssignmentStmt, index *ast.IndexExpr) (kir.Statement, error) {
	return a.arrayWrite(index, node.Operator, node.Value)
}

func (a *adapter) arrayLength(node *ast.CallExpr) (kir.Expression, error) {
	if len(node.Arguments) != 1 || node.Expanded || len(node.TypeArguments) != 0 {
		return kir.Expression{}, unsupported(node, "len/cap requires one array operand")
	}
	array, err := a.expression(node.Arguments[0])
	if err != nil {
		return kir.Expression{}, err
	}
	length, _, ok := kir.ArrayInfo(array.Type)
	if !ok {
		return kir.Expression{}, unsupported(node, "len/cap is connected only for fixed-length scalar arrays")
	}
	// Go's fixed-array len/cap is constant unless its operand contains a
	// function call or channel receive. Channels are not admitted by this bridge.
	if !arrayContainsCall(array) {
		return kir.Expression{Op: "constant", Type: kir.TypeConstInt, Value: fmt.Sprint(length)}, nil
	}
	return kir.Expression{Op: "array-len", Type: kir.TypeI64, Arguments: []kir.Expression{array}}, nil
}

func arrayContainsCall(e kir.Expression) bool {
	if e.Op == "call" || e.Op == "indirect-call" || e.Op == "minmax" {
		return true
	}
	for _, arg := range e.Arguments {
		if arrayContainsCall(arg) {
			return true
		}
	}
	return false
}
