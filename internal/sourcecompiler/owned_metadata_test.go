package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestOwnedMetadataRetainsHostedBoundary(t *testing.T) {
	m := sampleModule()
	m.Memory = kir.MemoryHosted
	owner := kir.OwnedScalarType(kir.TypeI64)
	typ := kir.RecordType([]kir.RecordField{{Name: "owner", Type: owner}, {Name: "total", Type: kir.TypeI64}})
	two := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "2"}
	initial := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "38"}
	ctor := kir.Expression{Op: "record-new", Type: typ, Fields: []string{"owner", "total"}, Arguments: []kir.Expression{{Op: "owned-new", Type: owner, Arguments: []kir.Expression{two}}, initial}}
	result := kir.Expression{Op: "record-field", Type: kir.TypeI64, Name: "total", Arguments: []kir.Expression{{Op: "variable", Type: typ, Name: "r"}}}
	update := kir.Statement{Op: "value-update", Name: "r", Type: typ, Path: []kir.ValueStep{{Field: "total"}}, Operator: "+", Value: &two}
	m.Functions[0].Body = []kir.Statement{{Op: "declare", Name: "r", Type: typ, Value: &ctor}, update, {Op: "return", Value: &result}}
	o := Options{Frontend: "unused", Emit: "cpp"}
	if _, err := Emit(o, m); err != nil {
		t.Fatal("hosted metadata write rejected", err)
	}
	o.Freestanding = true
	if out, err := Emit(o, m); err == nil || len(out) != 0 {
		t.Fatal("metadata write bypassed strict profile")
	}
}
