package kir

import (
	"bytes"
	"testing"
)

func nativeArgumentsModule() Module {
	m := nativeObjectModule()
	owner := m.Functions[0].Result
	m.Functions[2].Parameters = []Value{{Name: "self", Type: owner}, {Name: "other", Type: owner}}
	m.Functions[2].ForeignCPP.ParameterPassing = []string{"receiver", "const-ref"}
	m.Functions[2].ForeignCPP.Symbol = "merge"
	m.Functions = append(m.Functions, Function{Name: "Copy", Symbol: "copy", Result: TypeVoid, Parameters: []Value{{Name: "dst", Type: owner}, {Name: "src", Type: owner}}, ForeignCPP: &ForeignCPP{ObjectOperation: "function", Header: "native_counter.hpp", Symbol: "native_fixture::copy", ParameterPassing: []string{"ref", "const-ref"}, Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Reviewed independent native lvalue arguments without retention."}})
	return m
}
func TestNativeObjectReferenceArguments(t *testing.T) {
	m := nativeArgumentsModule()
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	n, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Encode(n)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("native argument transport", err)
	}
	f := n.Functions[len(n.Functions)-1]
	if f.Parameters[0].Ownership != OwnershipBorrowMut || f.Parameters[1].Ownership != OwnershipBorrow {
		t.Fatal("native argument ownership", f)
	}
	cpp, err := EmitCPP(n)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"(native_fixture::Counter&, const native_fixture::Counter&) noexcept", "native_function(p0.get(), p1.get())", "const native_fixture::Counter&) noexcept", "(p0.get().*method)(p1.get())"} {
		if !bytes.Contains(cpp, []byte(want)) {
			t.Fatal("native argument ABI", want)
		}
	}
}
func TestNativeObjectArgumentGuards(t *testing.T) {
	for _, modes := range [][]string{nil, {"ref"}, {"ref", "pointer"}, {"volatile-ref", "const-ref"}, {"ref", "const-ref", "ref"}} {
		m := nativeArgumentsModule()
		m.Functions[len(m.Functions)-1].ForeignCPP.ParameterPassing = modes
		if err := Validate(m); err == nil {
			t.Fatal("invalid native modes", modes)
		}
	}
	for _, mutate := range []func(*Function){
		func(f *Function) { f.Parameters[0].Ownership = OwnershipBorrow },
		func(f *Function) { f.ForeignCPP.NoEscape = false },
		func(f *Function) { f.ForeignCPP.LanguageLinkage = "c" },
		func(f *Function) { f.ForeignCPP.ReceiverQualifier = "&" },
		func(f *Function) { f.Parameters[0].Type = TypeI64; f.Parameters[1].Type = TypeI64 },
	} {
		m := nativeArgumentsModule()
		mutate(&m.Functions[len(m.Functions)-1])
		if err := Validate(m); err == nil {
			t.Fatal("invalid native argument contract")
		}
	}
}
