package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestBoundedObservationsRetainProfiles(t *testing.T) {
	m := sampleModule()
	m.Memory = kir.MemoryHosted
	owner := kir.BoundedBoxType(kir.TypeI64)
	ctor := kir.Expression{Op: "bounded-new", Type: owner, Arguments: []kir.Expression{{Op: "constant", Type: kir.TypeI64, Value: "42"}}}
	checked := kir.RecordType([]kir.RecordField{{Name: "ok", Type: kir.TypeBool}, {Name: "value", Type: kir.TypeI64}})
	read := kir.Expression{Op: "bounded-read", Type: checked, Arguments: []kir.Expression{ctor}}
	value := kir.Expression{Op: "record-field", Type: kir.TypeI64, Name: "value", Arguments: []kir.Expression{read}}
	m.Functions[0].Body = []kir.Statement{{Op: "return", Value: &value}}
	capacity := uint32(1)
	o := Options{Frontend: "unused", Emit: "cpp", BoxSlots: &capacity}
	if _, err := Emit(o, m); err != nil {
		t.Fatal("hosted observation rejected", err)
	}
	o.BoxSlots = nil
	if out, err := Emit(o, m); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "boxSlots") {
		t.Fatal("unconfigured temporary pool accepted", err)
	}
	o.BoxSlots, o.Freestanding = &capacity, true
	if out, err := Emit(o, m); err == nil || len(out) != 0 {
		t.Fatal("temporary observation bypassed strict source profile")
	}
}
