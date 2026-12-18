package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestMutableOwnerFieldsRetainHostedBoundary(t *testing.T) {
	m := sampleModule()
	m.Memory = kir.MemoryHosted
	owner := kir.OwnedScalarType(kir.TypeI64)
	typ := kir.RecordType([]kir.RecordField{{Name: "owner", Type: owner}})
	value := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "42"}
	ctor := kir.Expression{Op: "record-new", Type: typ, Fields: []string{"owner"}, Arguments: []kir.Expression{{Op: "owned-new", Type: owner, Arguments: []kir.Expression{value}}}}
	field := kir.Expression{Op: "record-field", Type: owner, Name: "owner", Arguments: []kir.Expression{{Op: "variable", Type: typ, Name: "r"}}}
	write := kir.Expression{Op: "owned-write", Type: kir.TypeVoid, Arguments: []kir.Expression{field, value}}
	read := kir.Expression{Op: "owned-read", Type: kir.TypeI64, Arguments: []kir.Expression{field}}
	m.Functions[0].Body = []kir.Statement{{Op: "declare", Name: "r", Type: typ, Value: &ctor}, {Op: "discard", Value: &write}, {Op: "return", Value: &read}}
	o := Options{Frontend: "unused", Emit: "cpp"}
	if _, err := Emit(o, m); err != nil {
		t.Fatal("hosted field update rejected", err)
	}
	o.Freestanding = true
	if out, err := Emit(o, m); err == nil || len(out) != 0 {
		t.Fatal("field update bypassed strict profile")
	}
}
