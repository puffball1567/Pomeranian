package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestIntegerConversionFreestandingBudget(t *testing.T) {
	for _, op := range []string{"integer-convert-checked", "integer-convert-saturating"} {
		e := kir.Expression{Op: op, Type: kir.TypeI8, Arguments: []kir.Expression{{Op: "constant", Type: kir.TypeI64, Value: "256"}}}
		if op == "integer-convert-checked" {
			e.Type = kir.RecordType([]kir.RecordField{{Name: "ok", Type: kir.TypeBool}, {Name: "value", Type: kir.TypeI8}})
			e = kir.Expression{Op: "record-field", Name: "value", Type: kir.TypeI8, Arguments: []kir.Expression{e}}
		}
		m := sampleModule()
		m.Functions[0].Result = kir.TypeI8
		m.Functions[0].Body[0].Value = &e
		o := Options{Frontend: "unused", Emit: "cpp", Freestanding: true, FreestandingMaxRecordFields: 2}
		if out, err := Emit(o, m); err != nil || len(out) == 0 {
			t.Fatal(op, err)
		}
		o.FreestandingMaxRecordFields = 1
		_, err := Emit(o, m)
		if (err != nil) != (op == "integer-convert-checked") {
			t.Fatal("record budget bypassed or scalar rejected", op, err)
		}
	}
}
