package kirbridge

import (
	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

func mixedWritePath(raw ast.Expression) bool {
	var array, record bool
	for {
		switch node := raw.(type) {
		case *ast.MemberExpr:
			record = true
			raw = node.Object
		case *ast.IndexExpr:
			array = true
			raw = node.Object
		default:
			return array && record
		}
	}
}

// Mixed paths are checked as a single address selection. Lowering a read and
// reusing its textual expression would copy a record or repeat selector calls.
func (a *adapter) valueWrite(raw ast.Expression, operator string, right ast.Expression) (kir.Statement, error) {
	original := raw
	var reverse []kir.ValueStep
	for {
		switch node := raw.(type) {
		case *ast.MemberExpr:
			if !node.Addressable || node.Static || node.Go || node.GoField || node.GoFieldViaPointer || node.VirtualDispatch || node.GenericMethod {
				return kir.Statement{}, unsupported(node, "value path requires ordinary addressable record fields")
			}
			reverse = append(reverse, kir.ValueStep{Field: node.Name})
			raw = node.Object
		case *ast.IndexExpr:
			if !node.Assignable {
				return kir.Statement{}, unsupported(node, "value path array must be assignable")
			}
			index, err := a.expressionExpected(node.Index, "")
			if err != nil {
				return kir.Statement{}, err
			}
			reverse = append(reverse, kir.ValueStep{Index: &index})
			raw = node.Object
		default:
			goto resolved
		}
	}
resolved:
	id, ok := raw.(*ast.IdentifierExpr)
	if !ok {
		return kir.Statement{}, unsupported(original, "value write requires an identifier root")
	}
	b, ok := a.bindings[key(id.ResolvedDeclaration)]
	if !ok {
		return kir.Statement{}, unsupported(id, "unresolved value write identity")
	}
	path := make([]kir.ValueStep, len(reverse))
	element := b.typ
	for i := range reverse {
		step := reverse[len(reverse)-1-i]
		path[i] = step
		if step.Index != nil {
			_, next, ok := kir.ArrayInfo(element)
			if !ok {
				return kir.Statement{}, unsupported(original, "value write index requires an array")
			}
			element = next
		} else {
			_, next, ok := kir.RecordFieldInfo(element, step.Field)
			if !ok {
				return kir.Statement{}, unsupported(original, "value write field requires a matching record")
			}
			element = next
		}
	}
	expected := element
	if operator == "<<=" || operator == ">>=" {
		expected = ""
	}
	value := kir.Expression{Op: "constant", Type: kir.TypeConstInt, Value: "1"}
	if right != nil {
		var err error
		value, err = a.expressionExpected(right, expected)
		if err != nil {
			return kir.Statement{}, err
		}
	}
	s := kir.Statement{Op: "value-set", Name: b.name, Type: b.typ, Path: path, Value: &value}
	if operator != "=" {
		op := compoundOperator(operator)
		if op == "" || integerWidths[element] == 0 {
			return kir.Statement{}, unsupported(original, "value update requires a fixed-width integer leaf")
		}
		s.Op, s.Operator = "value-update", op
	}
	return s, nil
}
