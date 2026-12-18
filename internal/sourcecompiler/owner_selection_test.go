package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestOwnerSelectionRetainsProfiles(t *testing.T) {
	for _, bounded := range []bool{false, true} {
		m := sampleModule()
		m.Memory = kir.MemoryHosted
		owner := kir.OwnedScalarType(kir.TypeI64)
		op := "owned-new"
		o := Options{Frontend: "unused", Emit: "cpp"}
		if bounded {
			owner = kir.BoundedBoxType(kir.TypeI64)
			op = "bounded-new"
			slots := uint32(1)
			o.BoxSlots = &slots
		} else {
			m.Memory = kir.MemoryHosted
		}
		value := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "42"}
		ctor := kir.Expression{Op: op, Type: owner, Arguments: []kir.Expression{value}}
		choice := kir.Expression{Op: "select", Type: owner, Arguments: []kir.Expression{{Op: "constant", Type: kir.TypeBool, Value: "true"}, ctor, ctor}}
		read := kir.Expression{Op: "owned-read", Type: kir.TypeI64, Arguments: []kir.Expression{{Op: "variable", Name: "p", Type: owner}}}
		if bounded {
			record := kir.RecordType([]kir.RecordField{{Name: "ok", Type: kir.TypeBool}, {Name: "value", Type: kir.TypeI64}})
			checked := kir.Expression{Op: "bounded-read", Type: record, Arguments: read.Arguments}
			read = kir.Expression{Op: "record-field", Name: "value", Type: kir.TypeI64, Arguments: []kir.Expression{checked}}
		}
		m.Functions[0].Body = []kir.Statement{{Op: "declare", Name: "p", Type: owner, Value: &choice}, {Op: "return", Value: &read}}
		if _, err := Emit(o, m); err != nil {
			t.Fatal("ordinary owner selection", bounded, err)
		}
		o.Freestanding = true
		if out, err := Emit(o, m); err == nil || len(out) != 0 {
			t.Fatal("owner selector bypassed strict source profile", bounded)
		}
	}
}
