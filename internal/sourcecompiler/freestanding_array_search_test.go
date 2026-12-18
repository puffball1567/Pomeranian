package sourcecompiler

import (
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestFreestandingArraySearchLimits(t *testing.T) {
	for _, op := range []string{"array-index-of", "array-last-index-of", "array-includes-value"} {
		result := kir.TypeI64
		if op == "array-includes-value" {
			result = kir.TypeBool
		}
		for _, element := range []kir.Type{kir.TypeI64, kir.TypeBool, kir.ArrayType(2, kir.TypeU8), kir.RecordType([]kir.RecordField{{Name: "value", Type: kir.TypeI64}})} {
			e := kir.Expression{Op: op, Type: result, Arguments: []kir.Expression{
				{Op: "variable", Name: "values", Type: kir.ArrayType(2, element)},
				{Op: "variable", Name: "needle", Type: element},
				{Op: "constant", Type: kir.TypeI64, Value: "-9223372036854775808"},
			}}
			if err := freestandingExpression(e, freestandingLimits{arrayElements: 4, recordFields: 1}); err != nil {
				t.Fatal(err)
			}
			for _, limits := range []freestandingLimits{{}, {arrayElements: 1, recordFields: 1}} {
				if freestandingExpression(e, limits) == nil {
					t.Fatal("search result hid an over-budget array input")
				}
			}
		}
		for _, element := range []kir.Type{kir.TypeString, kir.FunctionType(nil, kir.TypeI64), kir.RecordType([]kir.RecordField{{Name: "text", Type: kir.TypeString}})} {
			e := kir.Expression{Op: op, Type: result, Arguments: []kir.Expression{
				{Op: "variable", Name: "empty", Type: kir.ArrayType(0, element)},
				{Op: "variable", Name: "needle", Type: element},
			}}
			if freestandingExpression(e, freestandingLimits{arrayElements: 4, recordFields: 1}) == nil {
				t.Fatal("empty search admitted owned/callback values")
			}
		}
	}
}
