package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestFloatingBitsPreserveFreestandingBoundary(t *testing.T) {
	var expressions []kir.Expression
	for _, typ := range []kir.Type{kir.TypeF32, kir.TypeF64, kir.ArrayType(4, kir.TypeF32), kir.RecordType([]kir.RecordField{{Name: "value", Type: kir.TypeF64}})} {
		expressions = append(expressions, kir.Expression{Op: "layout-size", Type: kir.TypeI64, TypeArguments: []kir.Type{typ}})
	}
	for _, pair := range [][2]kir.Type{{kir.TypeF64, kir.TypeU64}, {kir.TypeF32, kir.TypeI32}} {
		expressions = append(expressions, kir.Expression{Op: "bit-cast", Type: pair[1], Arguments: []kir.Expression{{Op: "constant", Type: pair[0], Value: "1.0"}}})
	}
	for _, expression := range expressions {
		m := sampleModule()
		m.Functions[0].Result = expression.Type
		m.Functions[0].Body[0].Value = &expression
		ordinary := Options{Frontend: "unused", Emit: "cpp"}
		if _, err := Emit(ordinary, m); err != nil {
			t.Fatal("normal floating representation rejected", expression, err)
		}
		strict := ordinary
		strict.Freestanding = true
		strict.FreestandingMaxArrayElements = 32
		strict.FreestandingMaxRecordFields = 32
		if out, err := Emit(strict, m); err == nil || len(out) != 0 {
			t.Fatal("floating representation bypassed freestanding restriction", expression, err)
		}
	}
}
