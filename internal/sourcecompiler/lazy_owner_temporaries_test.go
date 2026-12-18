package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestLazyOwnerTemporariesRetainHostedBoundary(t *testing.T) {
	m := sampleModule()
	m.Memory = kir.MemoryHosted
	one := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "1"}
	allocation := kir.Expression{Op: "owned-new", Type: kir.OwnedScalarType(kir.TypeI64), Arguments: []kir.Expression{one}}
	read := kir.Expression{Op: "owned-read", Type: kir.TypeI64, Arguments: []kir.Expression{allocation}}
	choice := kir.Expression{Op: "select", Type: kir.TypeI64, Arguments: []kir.Expression{{Op: "constant", Type: kir.TypeBool, Value: "true"}, read, one}}
	m.Functions[0].Body = []kir.Statement{{Op: "return", Value: &choice}}
	o := Options{Frontend: "unused", Emit: "cpp"}
	if _, err := Emit(o, m); err != nil {
		t.Fatal("hosted temporary owner rejected", err)
	}
	o.Freestanding = true
	if out, err := Emit(o, m); err == nil || len(out) != 0 {
		t.Fatal("temporary owner bypassed freestanding storage restriction")
	}
}
