package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestFieldReferencesRetainHostedBoundary(t *testing.T) {
	m := sampleModule()
	m.Memory = kir.MemoryHosted
	owner := kir.OwnedScalarType(kir.TypeI64)
	typ := kir.RecordType([]kir.RecordField{{Name: "owner", Type: owner}})
	value := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "42"}
	box := kir.Expression{Op: "owned-new", Type: owner, Arguments: []kir.Expression{value}}
	ctor := kir.Expression{Op: "record-new", Type: typ, Fields: []string{"owner"}, Arguments: []kir.Expression{box}}
	field := kir.Expression{Op: "record-field", Type: owner, Name: "owner", Arguments: []kir.Expression{{Op: "variable", Type: typ, Name: "r"}}}
	ref := kir.Expression{Op: "ref-new", Type: kir.ScalarRefType(kir.TypeI64), Arguments: []kir.Expression{field}}
	snapshotType := kir.RecordType([]kir.RecordField{{Name: "ok", Type: kir.TypeBool}, {Name: "value", Type: kir.TypeI64}})
	read := kir.Expression{Op: "ref-read", Type: snapshotType, Arguments: []kir.Expression{ref}}
	result := kir.Expression{Op: "record-field", Name: "value", Type: kir.TypeI64, Arguments: []kir.Expression{read}}
	m.Functions[0].Body = []kir.Statement{{Op: "declare", Name: "r", Type: typ, Value: &ctor}, {Op: "return", Value: &result}}
	o := Options{Frontend: "unused", Emit: "cpp"}
	if _, err := Emit(o, m); err != nil {
		t.Fatal("hosted field reference rejected", err)
	}
	o.Freestanding = true
	if out, err := Emit(o, m); err == nil || len(out) != 0 {
		t.Fatal("field reference bypassed strict profile")
	}
}
