package kirbridge

import (
	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

func (a *adapter) recordType(ref ast.TypeRef, active map[identity]bool) (kir.Type, error) {
	shape := ref
	shape.Name, shape.Object, shape.ObjectFields = "boolean", false, nil
	if _, err := scalar(shape); err != nil {
		return "", err
	}
	var fields []kir.RecordField
	for _, field := range ref.ObjectFields {
		if field.GoEmbedded || field.GoTag != "" {
			return "", unsupported(ref, "native embedded/tagged fields are not connected")
		}
		typ, err := a.resolveValueType(field.Type, active)
		if err != nil {
			return "", err
		}
		name := field.Name
		// Inferred refs retain the source key in JSONName while Name may be
		// capitalized for Go emission. Explicit object refs use Name directly.
		if field.JSONName != "" {
			name = field.JSONName
		}
		fields = append(fields, kir.RecordField{Name: name, Type: typ})
	}
	typ := kir.RecordType(fields)
	if _, ok := kir.RecordInfo(typ); !ok {
		return "", unsupported(ref, "invalid value record fields")
	}
	return typ, nil
}

func (a *adapter) recordLiteral(node *ast.ObjectLiteralExpr) (kir.Expression, error) {
	if len(node.ResolvedFieldTypes) != len(node.Fields) || len(node.ResolvedFieldNames) != len(node.Fields) {
		return kir.Expression{}, unsupported(node, "record construction requires checked field metadata")
	}
	e := kir.Expression{Op: "record-new"}
	var fields []kir.RecordField
	for i, field := range node.Fields {
		typ, err := a.valueType(node.ResolvedFieldTypes[i])
		if err != nil {
			return e, err
		}
		value, err := a.expressionExpected(field.Value, typ)
		if err != nil {
			return e, err
		}
		fields = append(fields, kir.RecordField{Name: field.Name, Type: typ})
		e.Fields = append(e.Fields, field.Name)
		e.Arguments = append(e.Arguments, value)
	}
	e.Type = kir.RecordType(fields)
	return e, nil
}

func (a *adapter) recordField(node *ast.MemberExpr) (kir.Expression, error) {
	if node.Static || node.Go || node.GoField || node.GoFieldViaPointer || node.VirtualDispatch || node.GenericMethod {
		return kir.Expression{}, unsupported(node, "only ordinary value-record fields are connected")
	}
	value, err := a.expression(node.Object)
	if err != nil {
		return kir.Expression{}, err
	}
	_, typ, ok := kir.RecordFieldInfo(value.Type, node.Name)
	if !ok {
		return kir.Expression{}, unsupported(node, "member lacks a matching value-record field")
	}
	return kir.Expression{Op: "record-field", Type: typ, Name: node.Name, Arguments: []kir.Expression{value}}, nil
}

func (a *adapter) recordWrite(node *ast.MemberExpr, operator string, raw ast.Expression) (kir.Statement, error) {
	if mixedWritePath(node) {
		return a.valueWrite(node, operator, raw)
	}
	if !node.Addressable {
		return kir.Statement{}, unsupported(node, "record field must be addressable")
	}
	left, err := a.recordField(node)
	if err != nil {
		return kir.Statement{}, err
	}
	var reverse []string
	base := left
	for base.Op == "record-field" {
		reverse = append(reverse, base.Name)
		base = base.Arguments[0]
	}
	if base.Op != "variable" {
		return kir.Statement{}, unsupported(node, "record write requires an identifier-based field path")
	}
	var fields []string
	for i := len(reverse) - 1; i >= 0; i-- {
		fields = append(fields, reverse[i])
	}
	expected := left.Type
	if operator == "<<=" || operator == ">>=" {
		expected = ""
	}
	value := kir.Expression{Op: "constant", Type: kir.TypeConstInt, Value: "1"}
	if raw != nil {
		value, err = a.expressionExpected(raw, expected)
		if err != nil {
			return kir.Statement{}, err
		}
	}
	if operator != "=" {
		op := compoundOperator(operator)
		if op == "" || integerWidths[left.Type] == 0 {
			return kir.Statement{}, unsupported(node, "record compound updates require a fixed-width integer field")
		}
		value = kir.Expression{Op: "binary", Type: left.Type, Operator: op, Arguments: []kir.Expression{left, value}}
	}
	return kir.Statement{Op: "record-set", Type: base.Type, Name: base.Name, Fields: fields, Value: &value}, nil
}
