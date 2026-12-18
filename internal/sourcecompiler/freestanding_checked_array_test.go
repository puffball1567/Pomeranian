package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestFreestandingCheckedArrayBudgets(t *testing.T) {
	integer := func(n string) kir.Expression { return kir.Expression{Op: "constant", Type: kir.TypeI64, Value: n} }
	source := kir.ArrayType(2, kir.TypeI64)
	input := kir.Expression{Op: "array-new", Type: source, Arguments: []kir.Expression{integer("20"), integer("22")}}
	for _, write := range []bool{false, true} {
		result := kir.TypeI64
		op := "array-read"
		args := []kir.Expression{input, integer("-1")}
		if write {
			op = "array-write"
			result = source
			args = append(args, integer("99"))
		}
		e := kir.Expression{Op: op, Type: kir.RecordType([]kir.RecordField{{Name: "ok", Type: kir.TypeBool}, {Name: "value", Type: result}}), Arguments: args}
		if err := freestandingExpression(e, freestandingLimits{arrayElements: 2, recordFields: 3}); err != nil {
			t.Fatal(op, err)
		}
		for _, limits := range []freestandingLimits{{}, {arrayElements: 2}, {recordFields: 3}, {arrayElements: 1, recordFields: 3}, {arrayElements: 2, recordFields: 1}} {
			if freestandingExpression(e, limits) == nil {
				t.Fatal("checked operation bypassed storage opt-ins/budgets", op, limits)
			}
		}
	}
	for _, leaf := range []kir.Type{kir.TypeString, kir.TypeF32, kir.DynamicArrayType(kir.TypeI64), kir.FunctionType([]kir.Type{kir.TypeI64}, kir.TypeI64)} {
		e := kir.Expression{Op: "array-read", Type: kir.RecordType([]kir.RecordField{{Name: "ok", Type: kir.TypeBool}, {Name: "value", Type: leaf}}), Arguments: []kir.Expression{{Op: "variable", Name: "empty", Type: kir.ArrayType(0, leaf)}, integer("0")}}
		if freestandingExpression(e, freestandingLimits{arrayElements: 2, recordFields: 3}) == nil {
			t.Fatal("empty storage weakened the strict leaf profile", leaf)
		}
	}
}
