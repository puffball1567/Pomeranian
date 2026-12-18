package sourcecompiler

import (
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestFreestandingArrayFindCallbacksRejected(t *testing.T) {
	// Empty inputs still carry hosted callback signatures. An empty loop must
	// not silently weaken the profile's callback prohibition.
	for _, op := range []string{"array-find", "array-findLast", "array-findOr", "array-findLastOr"} {
		e := kir.Expression{Op: op, Type: kir.RecordType([]kir.RecordField{{Name: "ok", Type: kir.TypeBool}, {Name: "value", Type: kir.TypeI64}}), Arguments: []kir.Expression{
			{Op: "array-new", Type: kir.ArrayType(0, kir.TypeI64)},
			{Op: "function-nil", Type: kir.FunctionType([]kir.Type{kir.TypeI64}, kir.TypeBool)},
		}}
		if op == "array-findOr" || op == "array-findLastOr" {
			e.Type = kir.TypeI64
			e.Arguments = append(e.Arguments, kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "0"})
		}
		if err := freestandingExpression(e, freestandingLimits{arrayElements: 16, recordFields: 16}); err == nil {
			t.Fatalf("accepted hosted %s", op)
		}
	}
}
