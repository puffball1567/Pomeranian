package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestFloatingIntegerPreservesFreestandingBoundary(t *testing.T) {
	for _, from := range []kir.Type{kir.TypeF32, kir.TypeF64} {
		result := kir.RecordType([]kir.RecordField{{Name: "ok", Type: kir.TypeBool}, {Name: "value", Type: kir.TypeI64}})
		expression := kir.Expression{Op: "float-to-integer", Type: result, Arguments: []kir.Expression{{Op: "constant", Type: from, Value: "1.75"}}}
		value := kir.Expression{Op: "record-field", Type: kir.TypeI64, Name: "value", Arguments: []kir.Expression{expression}}
		m := sampleModule()
		m.Functions[0].Body[0].Value = &value
		ordinary := Options{Frontend: "unused", Emit: "cpp"}
		if _, err := Emit(ordinary, m); err != nil {
			t.Fatal("ordinary checked conversion rejected", err)
		}
		strict := ordinary
		strict.Freestanding = true
		strict.FreestandingMaxRecordFields = 32
		if out, err := Emit(strict, m); err == nil || len(out) != 0 {
			t.Fatal("checked conversion bypassed freestanding floating boundary", err)
		}
	}
}
