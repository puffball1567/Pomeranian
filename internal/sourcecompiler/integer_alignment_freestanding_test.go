package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestIntegerAlignmentFreestandingBudget(t *testing.T) {
	for _, op := range []string{"integer-bit-ceil-checked", "integer-align-up", "integer-align-down", "integer-is-aligned"} {
		e := kir.Expression{Op: op, Type: kir.TypeBool, Arguments: []kir.Expression{{Op: "constant", Type: kir.TypeU64, Value: "18446744073709551615"}}}
		if op != "integer-bit-ceil-checked" {
			e.Arguments = append(e.Arguments, kir.Expression{Op: "constant", Type: kir.TypeU64, Value: "0"})
		}
		if op != "integer-is-aligned" {
			e.Type = kir.RecordType([]kir.RecordField{{Name: "ok", Type: kir.TypeBool}, {Name: "value", Type: kir.TypeU64}})
			e = kir.Expression{Op: "record-field", Name: "ok", Type: kir.TypeBool, Arguments: []kir.Expression{e}}
		}
		m := sampleModule()
		m.Functions[0].Result = kir.TypeBool
		m.Functions[0].Body[0].Value = &e
		o := Options{Frontend: "unused", Emit: "cpp", Freestanding: true, FreestandingMaxRecordFields: 2}
		if out, err := Emit(o, m); err != nil || len(out) == 0 {
			t.Fatal(op, err)
		}
		o.FreestandingMaxRecordFields = 1
		_, err := Emit(o, m)
		if (err != nil) != (op != "integer-is-aligned") {
			t.Fatal("record budget bypassed or predicate rejected", op, err)
		}
	}
}
