package sourcecompiler

import (
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestFreestandingArraySpliceLimits(t *testing.T) {
	bound := func(value string) kir.Expression {
		return kir.Expression{Op: "constant", Type: kir.TypeI64, Value: value}
	}
	input := kir.Expression{Op: "variable", Name: "input", Type: kir.ArrayType(2, kir.TypeI64)}
	e := kir.Expression{Op: "array-splice", Type: kir.ArrayType(1, kir.TypeI64), Arguments: []kir.Expression{input, bound("0"), bound("2"), bound("7")}}
	if err := freestandingExpression(e, freestandingLimits{arrayElements: 2}); err != nil {
		t.Fatal(err)
	}
	for _, limits := range []freestandingLimits{{}, {arrayElements: 1}} {
		if freestandingExpression(e, limits) == nil {
			t.Fatal("small result hid source cap")
		}
	}
	e.Type = kir.ArrayType(3, kir.TypeI64)
	e.Arguments[2] = bound("0")
	if freestandingExpression(e, freestandingLimits{arrayElements: 2}) == nil {
		t.Fatal("result cap bypassed")
	}
	for _, element := range []kir.Type{kir.TypeString, kir.FunctionType(nil, kir.TypeI64), kir.RecordType([]kir.RecordField{{Name: "value", Type: kir.TypeString}})} {
		e := kir.Expression{Op: "array-splice", Type: kir.ArrayType(0, element), Arguments: []kir.Expression{{Op: "variable", Name: "empty", Type: kir.ArrayType(0, element)}, bound("0"), bound("0")}}
		if freestandingExpression(e, freestandingLimits{arrayElements: 4, recordFields: 2}) == nil {
			t.Fatal("zero result admitted owned/callback type")
		}
	}
}
