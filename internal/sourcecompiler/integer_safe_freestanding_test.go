package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestIntegerSafeFreestandingBudget(t *testing.T) {
	checked := kir.RecordType([]kir.RecordField{{Name: "ok", Type: kir.TypeBool}, {Name: "value", Type: kir.TypeI64}})
	for i, op := range []string{"integer-try-div", "integer-try-rem", "integer-try-neg", "integer-try-abs", "integer-saturating-neg", "integer-saturating-abs"} {
		e := kir.Expression{Op: op, Type: kir.TypeI64, Arguments: []kir.Expression{{Op: "constant", Type: kir.TypeI64, Value: "84"}}}
		if i < 2 {
			e.Arguments = append(e.Arguments, kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "0"})
		}
		if i < 4 {
			e.Type = checked
			e = kir.Expression{Op: "record-field", Name: "value", Type: kir.TypeI64, Arguments: []kir.Expression{e}}
		}
		m := sampleModule()
		m.Functions[0].Body[0].Value = &e
		o := Options{Frontend: "unused", Emit: "cpp", Freestanding: true, FreestandingMaxRecordFields: 2}
		if out, err := Emit(o, m); err != nil || len(out) == 0 {
			t.Fatal(op, err)
		}
		o.FreestandingMaxRecordFields = 1
		_, err := Emit(o, m)
		if (err != nil) != (i < 4) {
			t.Fatal("record budget bypassed or scalar rejected", op, err)
		}
	}
}
