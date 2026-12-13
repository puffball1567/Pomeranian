package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestNativeReceiverQualifiers(t *testing.T) {
	for _, q := range []string{"&", "&&"} {
		for _, index := range []int{1, 2} {
			m := nativeObjectModule()
			m.Functions[index].ForeignCPP.ReceiverQualifier = q
			if err := Validate(m); err != nil {
				t.Fatal(q, index, err)
			}
			p := InferOwnership(m).Functions[index].Parameters[0]
			want := OwnershipBorrow
			if index == 2 {
				want = OwnershipBorrowMut
			}
			if q == "&&" {
				want = OwnershipConsume
			}
			if p.Ownership != want {
				t.Fatal(q, index, p)
			}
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
				t.Fatal("receiver transport", err)
			}
			cpp, err := EmitCPP(n)
			if err != nil {
				t.Fatal(err)
			}
			suffix := " " + q + " noexcept"
			if index == 1 {
				suffix = " const" + suffix
			}
			if !strings.Contains(string(cpp), suffix) {
				t.Fatal("member pointer lost qualifier", q)
			}
			if q == "&&" && !strings.Contains(string(cpp), "std::move(p0.get()).*method") {
				t.Fatal("rvalue receiver missing")
			}
		}
	}
}

func TestNativeReceiverOwnership(t *testing.T) {
	m := nativeObjectModule()
	owner := m.Functions[0].Result
	m.Functions[1].ForeignCPP.ReceiverQualifier = "&&"
	m.Functions[4].Body = []Statement{ownedDeclare("c", ownedCall("create", owner)), ownedDeclare("first", ownedCall("read", TypeI64, ownedVar("c", owner))), ownedReturn(ownedCall("read", TypeI64, ownedVar("c", owner)))}
	if err := Validate(m); err == nil {
		t.Fatal("rvalue receiver reused")
	}
	m.Functions[4].Body = []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}
	m.Functions[3].Result = TypeI64
	m.Functions[3].Body = []Statement{ownedReturn(ownedCall("read", TypeI64, ownedVar("self", owner)))}
	if got := InferOwnership(m).Functions[3].Parameters[0].Ownership; got != OwnershipConsume {
		t.Fatal("delegation did not consume", got)
	}
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	m.Functions[3].Parameters[0].NoConsume = true
	if err := Validate(m); err == nil {
		t.Fatal("noConsume allowed receiver consumption")
	}
}

func TestNativeReceiverQualifierGuards(t *testing.T) {
	for _, q := range []string{"rvalue", "&& noexcept", "volatile", "&; injected"} {
		m := nativeObjectModule()
		m.Functions[1].ForeignCPP.ReceiverQualifier = q
		if err := Validate(m); err == nil {
			t.Fatal("invalid qualifier", q)
		}
	}
	for _, i := range []int{0, 1} {
		m := nativeObjectModule()
		m.Functions[i].ForeignCPP.ReceiverQualifier = "&"
		if i == 1 {
			m.Functions[i].ForeignCPP.ObjectOperation = ""
		}
		if err := Validate(m); err == nil {
			t.Fatal("qualifier on nonmethod", i)
		}
	}
	for _, mode := range []OwnershipMode{OwnershipBorrow, OwnershipBorrowMut, OwnershipValue} {
		m := nativeObjectModule()
		m.Functions[1].ForeignCPP.ReceiverQualifier = "&&"
		m.Functions[1].Parameters[0].Ownership = mode
		if err := Validate(m); err == nil {
			t.Fatal("rvalue owner mode", mode)
		}
	}
	m := nativeObjectModule()
	m.Functions[1].ForeignCPP.ReceiverQualifier = "&&"
	m.Functions[1].Parameters[0].NoConsume = true
	if err := Validate(m); err == nil {
		t.Fatal("contradictory noConsume")
	}
}

func TestNativeReceiverDeclaringClass(t *testing.T) {
	m := nativeObjectModule()
	m.Functions[1].ForeignCPP.DeclaringClass = "provider::Base"
	encoded, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil || !bytes.Contains(cpp, []byte("(::provider::Base::*)")) ||
		!bytes.Contains(cpp, []byte("*, ::provider::Base*>")) {
		t.Fatalf("declaring class did not reach the native receiver adapter: %v", err)
	}
	m.Functions[1].ForeignCPP.DeclaringClass = "provider::Base<int>"
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "declaringClass") {
		t.Fatalf("invalid declaring class accepted: %v", err)
	}
	m.Functions[1].ForeignCPP.DeclaringClass = ""
	m.Functions[0].ForeignCPP.DeclaringClass = "provider::Base"
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "declaringClass") {
		t.Fatalf("declaring class accepted on a constructor: %v", err)
	}
}
