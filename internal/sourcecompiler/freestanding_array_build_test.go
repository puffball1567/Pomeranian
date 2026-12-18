package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestFreestandingArrayBuildLimits(t *testing.T) {
	integer := func(n string) kir.Expression { return kir.Expression{Op: "constant", Type: kir.TypeI64, Value: n} }
	input := kir.Expression{Op: "array-new", Type: kir.ArrayType(2, kir.TypeI64), Arguments: []kir.Expression{integer("1"), integer("2")}}
	repeated := kir.Expression{Op: "array-repeat", Type: kir.ArrayType(2, input.Type), Arguments: []kir.Expression{input, integer("2")}}
	sliced := kir.Expression{Op: "array-slice", Type: kir.ArrayType(1, input.Type), Arguments: []kir.Expression{repeated, integer("1"), integer("2")}}
	flattened := kir.Expression{Op: "array-flat", Type: input.Type, Arguments: []kir.Expression{sliced}}
	for _, expr := range []kir.Expression{repeated, sliced, flattened} {
		if err := freestandingExpression(expr, freestandingLimits{arrayElements: 4}); err != nil {
			t.Fatal(err)
		}
		// The small output must not hide an over-budget input/intermediate.
		if err := freestandingExpression(expr, freestandingLimits{arrayElements: 3}); err == nil {
			t.Fatal("input cap bypassed")
		}
		if err := freestandingExpression(expr, freestandingLimits{}); err == nil {
			t.Fatal("array opt-in bypassed")
		}
	}
	for _, element := range []kir.Type{kir.TypeString, kir.FunctionType([]kir.Type{kir.TypeI64}, kir.TypeI64)} {
		empty := kir.Expression{Op: "array-repeat", Type: kir.ArrayType(0, element), Arguments: []kir.Expression{{Op: "variable", Type: element, Name: "value"}, integer("0")}}
		if freestandingExpression(empty, freestandingLimits{arrayElements: 4}) == nil {
			t.Fatal("empty output admitted an owned/callback value")
		}
	}
	fieldType := kir.RecordType([]kir.RecordField{{Name: "value", Type: kir.TypeI64}})
	record := kir.Expression{Op: "record-new", Type: fieldType, Fields: []string{"value"}, Arguments: []kir.Expression{integer("1")}}
	records := kir.Expression{Op: "array-repeat", Type: kir.ArrayType(2, fieldType), Arguments: []kir.Expression{record, integer("2")}}
	if err := freestandingExpression(records, freestandingLimits{arrayElements: 2, recordFields: 1}); err != nil {
		t.Fatal(err)
	}
	if freestandingExpression(records, freestandingLimits{arrayElements: 2}) == nil {
		t.Fatal("record opt-in bypassed")
	}
}
