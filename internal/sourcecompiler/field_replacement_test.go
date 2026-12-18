package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestFieldReplacementRetainsHostedBoundary(t *testing.T) {
	m := sampleModule()
	m.Memory = kir.MemoryHosted
	owner := kir.OwnedScalarType(kir.TypeI64)
	typ := kir.RecordType([]kir.RecordField{{Name: "owner", Type: owner}})
	value := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "42"}
	box := kir.Expression{Op: "owned-new", Type: owner, Arguments: []kir.Expression{value}}
	ctor := kir.Expression{Op: "record-new", Type: typ, Fields: []string{"owner"}, Arguments: []kir.Expression{box}}
	read := kir.Expression{Op: "owned-read", Type: kir.TypeI64, Arguments: []kir.Expression{{Op: "record-field", Type: owner, Name: "owner", Arguments: []kir.Expression{{Op: "variable", Type: typ, Name: "r"}}}}}
	replacement := kir.Statement{Op: "value-set", Name: "r", Type: typ, Path: []kir.ValueStep{{Field: "owner"}}, Value: &box}
	m.Functions[0].Body = []kir.Statement{{Op: "declare", Name: "r", Type: typ, Value: &ctor}, replacement, {Op: "return", Value: &read}}
	o := Options{Frontend: "unused", Emit: "cpp"}
	if _, err := Emit(o, m); err != nil {
		t.Fatal("hosted Box replacement rejected", err)
	}
	o.Freestanding = true
	if out, err := Emit(o, m); err == nil || len(out) != 0 {
		t.Fatal("Box replacement bypassed strict profile")
	}
}
