package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestIntegerNumberTheoryFreestandingBudget(t *testing.T) {
	for _, op := range []string{"integer-midpoint", "integer-try-gcd", "integer-try-lcm"} {
		e := kir.Expression{Op: op, Type: kir.TypeI64, Arguments: []kir.Expression{{Op: "constant", Type: kir.TypeI64, Value: "-9223372036854775808"}, {Op: "constant", Type: kir.TypeI64, Value: "0"}}}
		if op != "integer-midpoint" {
			e.Type = kir.RecordType([]kir.RecordField{{Name: "ok", Type: kir.TypeBool}, {Name: "value", Type: kir.TypeI64}})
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
		if (err != nil) != (op != "integer-midpoint") {
			t.Fatal("record budget bypassed or scalar rejected", op, err)
		}
	}
}
