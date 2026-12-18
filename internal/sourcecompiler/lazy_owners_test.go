package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestLazyOwnersRetainHostedBoundary(t *testing.T) {
	m := sampleModule()
	m.Memory = kir.MemoryHosted
	owner := kir.OwnedScalarType(kir.TypeI64)
	one := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "1"}
	allocation := kir.Expression{Op: "owned-new", Type: owner, Arguments: []kir.Expression{one}}
	read := kir.Expression{Op: "owned-read", Type: kir.TypeI64, Arguments: []kir.Expression{{Op: "variable", Name: "p", Type: owner}}}
	choice := kir.Expression{Op: "select", Type: kir.TypeI64, Arguments: []kir.Expression{{Op: "constant", Type: kir.TypeBool, Value: "true"}, read, one}}
	m.Functions[0].Body = []kir.Statement{{Op: "declare", Name: "p", Type: owner, Value: &allocation}, {Op: "return", Value: &choice}}
	o := Options{Frontend: "unused", Emit: "cpp"}
	if _, err := Emit(o, m); err != nil {
		t.Fatal("ordinary conditional owner rejected", err)
	}
	o.Freestanding = true
	if out, err := Emit(o, m); err == nil || len(out) != 0 {
		t.Fatal("conditional owner bypassed freestanding profile")
	}
}
