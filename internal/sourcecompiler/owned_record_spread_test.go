package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestOwnedRecordSpreadRetainsHostedBoundary(t *testing.T) {
	m := sampleModule()
	m.Memory = kir.MemoryHosted
	owner := kir.OwnedScalarType(kir.TypeI64)
	typ := kir.RecordType([]kir.RecordField{{Name: "owner", Type: owner}, {Name: "tag", Type: kir.TypeI64}})
	tagType := kir.RecordType([]kir.RecordField{{Name: "tag", Type: kir.TypeI64}})
	one := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "1"}
	ctor := kir.Expression{Op: "record-new", Type: typ, Fields: []string{"owner", "tag"}, Arguments: []kir.Expression{{Op: "owned-new", Type: owner, Arguments: []kir.Expression{one}}, one}}
	override := kir.Expression{Op: "record-new", Type: tagType, Fields: []string{"tag"}, Arguments: []kir.Expression{one}}
	merge := kir.Expression{Op: "record-merge", Type: typ, Arguments: []kir.Expression{{Op: "variable", Type: typ, Name: "r"}, override}}
	result := kir.Expression{Op: "record-field", Type: kir.TypeI64, Name: "tag", Arguments: []kir.Expression{{Op: "variable", Type: typ, Name: "s"}}}
	m.Functions[0].Body = []kir.Statement{{Op: "declare", Name: "r", Type: typ, Value: &ctor}, {Op: "declare", Name: "s", Type: typ, Value: &merge}, {Op: "return", Value: &result}}
	o := Options{Frontend: "unused", Emit: "cpp"}
	if _, err := Emit(o, m); err != nil {
		t.Fatal("hosted spread rejected", err)
	}
	o.Freestanding = true
	if out, err := Emit(o, m); err == nil || len(out) != 0 {
		t.Fatal("hosted owner spread bypassed strict profile")
	}
}
