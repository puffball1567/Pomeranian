package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestOwnerProjectionsRetainHostedBoundary(t *testing.T) {
	m := sampleModule()
	m.Memory = kir.MemoryHosted
	owner := kir.OwnedScalarType(kir.TypeI64)
	typ := kir.RecordType([]kir.RecordField{{Name: "owner", Type: owner}, {Name: "tag", Type: kir.TypeI64}})
	one := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "1"}
	ctor := kir.Expression{Op: "record-new", Type: typ, Fields: []string{"owner", "tag"}, Arguments: []kir.Expression{{Op: "owned-new", Type: owner, Arguments: []kir.Expression{one}}, one}}
	field := kir.Expression{Op: "record-field", Type: owner, Name: "owner", Arguments: []kir.Expression{{Op: "variable", Type: typ, Name: "r"}}}
	read := kir.Expression{Op: "owned-read", Type: kir.TypeI64, Arguments: []kir.Expression{field}}
	choice := kir.Expression{Op: "select", Type: kir.TypeI64, Arguments: []kir.Expression{{Op: "constant", Type: kir.TypeBool, Value: "true"}, read, one}}
	m.Functions[0].Body = []kir.Statement{{Op: "declare", Name: "r", Type: typ, Value: &ctor}, {Op: "return", Value: &choice}}
	o := Options{Frontend: "unused", Emit: "cpp"}
	if _, err := Emit(o, m); err != nil {
		t.Fatal("hosted projection rejected", err)
	}
	o.Freestanding = true
	if out, err := Emit(o, m); err == nil || len(out) != 0 {
		t.Fatal("projection bypassed strict source profile")
	}
}
