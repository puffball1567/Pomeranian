package kirbridge

import (
	"fmt"

	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

// Integer range snapshots its bound and keeps an independent native counter.
// A mutable iteration binding is copied into a fresh body scope each time;
// assigning that binding cannot alter the counter or reevaluate the bound.
func (a *adapter) integerRange(node *ast.ForRangeStmt) (kir.Statement, error) {
	if node.Kind != ast.IntegerRange || len(node.Bindings) != 1 || node.Body == nil {
		return kir.Statement{}, unsupported(node, "only single-binding integer range is connected")
	}
	source := node.Bindings[0]
	bound, err := a.expression(node.Source)
	if err != nil {
		return kir.Statement{}, err
	}
	typ := bound.Type
	if source.Name != "_" {
		typ, err = a.valueType(source.ResolvedType)
		if err != nil {
			return kir.Statement{}, err
		}
	}
	if integerWidths[typ] == 0 {
		return kir.Statement{}, unsupported(node, "integer range needs a fixed-width integer")
	}
	bound, err = contextualize(node.Source, bound, typ)
	if err != nil {
		return kir.Statement{}, err
	}
	boundName := a.temporaryName()
	counterName := a.temporaryName()
	boundValue := kir.Expression{Op: "variable", Name: boundName, Type: typ}
	counter := kir.Expression{Op: "variable", Name: counterName, Type: typ}
	zero := kir.Expression{Op: "constant", Type: typ, Value: "0"}
	init := []kir.Statement{
		{Op: "declare", Name: boundName, Type: typ, Value: &bound},
		{Op: "declare", Name: counterName, Type: typ, Value: &zero},
	}
	var iteration []kir.Statement
	if source.Name != "_" {
		name := a.temporaryName()
		a.bindings[key(source.NameSpan)] = binding{name: name, typ: typ, readOnly: node.Constant}
		iteration = append(iteration, kir.Statement{Op: "declare", Name: name, Type: typ, Value: &counter})
		if !source.Used {
			value := kir.Expression{Op: "variable", Name: name, Type: typ}
			iteration = append(iteration, kir.Statement{Op: "discard", Value: &value})
		}
	}
	body, err := a.statements(node.Body.Statements)
	if err != nil {
		return kir.Statement{}, err
	}
	one := kir.Expression{Op: "constant", Type: typ, Value: "1"}
	next := kir.Expression{Op: "binary", Operator: "+", Type: typ, Arguments: []kir.Expression{counter, one}}
	post := []kir.Statement{{Op: "assign", Name: counterName, Type: typ, Value: &next}}
	body, fallsThrough := sequenceForPost(body, post)
	iteration = append(iteration, body...)
	loopBody := []kir.Statement{{Op: "block", Body: iteration}}
	if fallsThrough {
		loopBody = append(loopBody, post...)
	}
	// The last increment reaches bound, never bound+1: even a maximal bound
	// terminates without signed overflow or unsigned wraparound at the backedge.
	condition := kir.Expression{Op: "binary", Operator: "<", Type: kir.TypeBool, Arguments: []kir.Expression{counter, boundValue}}
	loop := kir.Statement{Op: "while", Condition: &condition, Body: loopBody}
	return kir.Statement{Op: "block", Body: append(init, loop)}, nil
}

func (a *adapter) temporaryName() string {
	name := fmt.Sprintf("v%d", a.next)
	a.next++
	return name
}
