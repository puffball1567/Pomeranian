package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestFreestandingSequenceBudgets(t *testing.T) {
	source := kir.ArrayType(2, kir.TypeI64)
	e := kir.Expression{Op: "sequence-at", Type: kir.RecordType([]kir.RecordField{{Name: "ok", Type: kir.TypeBool}, {Name: "value", Type: kir.TypeI64}}), Arguments: []kir.Expression{{Op: "variable", Name: "input", Type: source}, {Op: "constant", Type: kir.TypeI64, Value: "-1"}}}
	if err := freestandingExpression(e, freestandingLimits{arrayElements: 2, recordFields: 3}); err != nil {
		t.Fatal(err)
	}
	for _, limits := range []freestandingLimits{{}, {arrayElements: 2}, {recordFields: 3}, {arrayElements: 1, recordFields: 3}, {arrayElements: 2, recordFields: 1}} {
		if freestandingExpression(e, limits) == nil {
			t.Fatal("sequence access bypassed storage budgets", limits)
		}
	}
	for _, source := range []kir.Type{kir.TypeString, kir.DynamicArrayType(kir.TypeI64)} {
		bad := e
		bad.Arguments = append([]kir.Expression{}, e.Arguments...)
		bad.Arguments[0].Type = source
		if freestandingExpression(bad, freestandingLimits{arrayElements: 4096, recordFields: 64}) == nil {
			t.Fatal("hosted input accepted", source)
		}
	}
	for _, op := range []string{"sequence-at-or", "sequence-read-or"} {
		fallback := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "7"}
		read := kir.Expression{Op: op, Type: kir.TypeI64, Arguments: []kir.Expression{e.Arguments[0], e.Arguments[1], fallback}}
		if err := freestandingExpression(read, freestandingLimits{arrayElements: 2}); err != nil {
			t.Fatal(op, err)
		}
		if freestandingExpression(read, freestandingLimits{arrayElements: 1}) == nil {
			t.Fatal(op, "bypassed array budget")
		}
		for _, hosted := range []kir.Type{kir.TypeString, kir.DynamicArrayType(kir.TypeI64)} {
			read.Arguments[0].Type = hosted
			if freestandingExpression(read, freestandingLimits{arrayElements: 2}) == nil {
				t.Fatal(op, "accepted hosted input", hosted)
			}
		}
	}
}
