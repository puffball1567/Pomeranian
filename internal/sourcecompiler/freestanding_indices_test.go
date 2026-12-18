package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestFreestandingMultiIndexValidation(t *testing.T) {
	index := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "0"}
	for _, operation := range []string{"array-set", "array-update"} {
		statement := kir.Statement{Op: operation, Name: "grid", Indices: []kir.Expression{index, index}, Value: &index}
		if err := freestandingStatements([]kir.Statement{statement}, freestandingLimits{arrayElements: 6}); err != nil {
			t.Fatalf("%s: %v", operation, err)
		}
		for _, invalid := range []kir.Expression{
			{Op: "constant", Type: kir.TypeString, Value: "hosted"},
			{Op: "array-map", Type: kir.TypeI64},
			{Op: "constant", Type: kir.TypeI64, TypeArguments: []kir.Type{kir.TypeI64}},
		} {
			for slot := 0; slot < 2; slot++ {
				statement.Indices = []kir.Expression{index, index}
				statement.Indices[slot] = invalid
				if freestandingStatements([]kir.Statement{statement}, freestandingLimits{arrayElements: 6}) == nil {
					t.Fatalf("%s accepted unsupported index %d: %+v", operation, slot, invalid)
				}
			}
		}
	}
	if freestandingStatements([]kir.Statement{{Op: "return", Indices: []kir.Expression{index}, Value: &index}}, freestandingLimits{}) == nil {
		t.Fatal("non-array operation accepted multi-index metadata")
	}
}
