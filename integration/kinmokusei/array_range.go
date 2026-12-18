package kirbridge

import (
	"fmt"

	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

func (a *adapter) arrayRange(node *ast.ForRangeStmt) (kir.Statement, error) {
	if node.Body == nil || len(node.Bindings) < 1 || len(node.Bindings) > 2 {
		return kir.Statement{}, unsupported(node, "array range requires a value binding")
	}
	if len(node.Bindings) == 2 && node.Bindings[0].Name != "_" {
		return kir.Statement{}, unsupported(node, "array range index bindings need machine-width integer support")
	}
	array, err := a.expression(node.Source)
	if err != nil {
		return kir.Statement{}, err
	}
	length, element, ok := kir.ArrayInfo(array.Type)
	if !ok {
		return kir.Statement{}, unsupported(node, "collection range requires a fixed-length scalar array")
	}
	value := node.Bindings[len(node.Bindings)-1]
	needed := value.Name != "_" && (value.Used || value.Assigned)
	var init, iteration []kir.Statement
	counterName := a.temporaryName()
	counter := kir.Expression{Op: "variable", Name: counterName, Type: kir.TypeI64}
	zero := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "0"}
	if needed {
		// Value iteration snapshots the array, including when the source
		// variable or its elements are changed inside the loop.
		arrayName := a.temporaryName()
		init = append(init, kir.Statement{Op: "declare", Name: arrayName, Type: array.Type, Value: &array})
		snapshot := kir.Expression{Op: "variable", Name: arrayName, Type: array.Type}
		read := kir.Expression{Op: "array-index", Type: element, Arguments: []kir.Expression{snapshot, counter}}
		name := a.temporaryName()
		a.bindings[key(value.NameSpan)] = binding{name: name, typ: element, readOnly: node.Constant}
		iteration = append(iteration, kir.Statement{Op: "declare", Name: name, Type: element, Value: &read})
	} else if arrayContainsCall(array) {
		// A range with no required value binding omits evaluation only when
		// its fixed length is constant under the Go array-range rules.
		init = append(init, kir.Statement{Op: "discard", Value: &array})
	}
	init = append(init, kir.Statement{Op: "declare", Name: counterName, Type: kir.TypeI64, Value: &zero})
	body, err := a.statements(node.Body.Statements)
	if err != nil {
		return kir.Statement{}, err
	}
	one := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "1"}
	next := kir.Expression{Op: "binary", Type: kir.TypeI64, Operator: "+", Arguments: []kir.Expression{counter, one}}
	post := []kir.Statement{{Op: "assign", Name: counterName, Type: kir.TypeI64, Value: &next}}
	body, fallsThrough := sequenceForPost(body, post)
	loopBody := []kir.Statement{{Op: "block", Body: append(iteration, body...)}}
	if fallsThrough {
		loopBody = append(loopBody, post...)
	}
	bound := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: fmt.Sprint(length)}
	condition := kir.Expression{Op: "binary", Type: kir.TypeBool, Operator: "<", Arguments: []kir.Expression{counter, bound}}
	return kir.Statement{Op: "block", Body: append(init, kir.Statement{Op: "while", Condition: &condition, Body: loopBody})}, nil
}
