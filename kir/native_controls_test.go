package kir

import (
	"bytes"
	"strings"
	"testing"
)

func nativeControlModule() Module {
	m := nativeObjectModule()
	owner := m.Functions[0].Result
	c := ownedVar("c", owner)
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	f := &m.Functions[4]
	f.Body = []Statement{ownedDeclare("c", ownedCall("create", owner)),
		{Op: "while", Condition: ptrExpression(effectBool(false)), Body: []Statement{
			{Op: "switch", Value: &zero, Cases: []SwitchCase{{Default: true, Body: []Statement{ownedDeclare("taken", c), ownedAssign("c", ownedCall("create", owner)), {Op: "continue"}}}}},
		}}, ownedReturn(ownedCall("read", TypeI64, c))}
	return m
}
func TestNativeControlsTransport(t *testing.T) {
	m := nativeControlModule()
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Encode(decoded)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("native control transport", err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil || !strings.Contains(string(cpp), "kir_native_owner<native_fixture::Counter>") {
		t.Fatal(err)
	}
	if _, err := EmitGo(decoded, "sample"); err == nil {
		t.Fatal("native Go profile opened")
	}
}
func TestNativeControlsOwnershipBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name       string
		edit       func(*Module)
		diagnostic string
	}{
		{"backedge", func(m *Module) {
			c := &m.Functions[4].Body[1].Body[0].Cases[0]
			c.Body = append(c.Body[:1], c.Body[2:]...)
		}, "ownership backedges"},
		{"break after move", func(m *Module) {
			c := &m.Functions[4].Body[1].Body[0].Cases[0]
			c.Body = []Statement{c.Body[0], {Op: "break"}}
			m.Functions[4].Body[1].Body = append(m.Functions[4].Body[1].Body, Statement{Op: "break"})
		}, "used after consume"},
		{"case consumes moved subject again", func(m *Module) {
			o := m.Functions[0].Result
			m.Functions = append(m.Functions, Function{Name: "Drain", Symbol: "drain_native", Parameters: []Value{{Name: "p", Type: o}}, Result: TypeI64, Body: []Statement{ownedDeclare("moved", ownedVar("p", o)), ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}})
			m.Functions[4].Body[1].Body[0].Value = ptrExpression(ownedCall("drain_native", TypeI64, ownedVar("c", o)))
		}, "used after consume"},
		{"const mutation", func(m *Module) {
			m.Functions[4].Body[0].ReadOnly = true
			m.Functions[4].Body[1].Body = []Statement{ownedDiscard(ownedCall("add", TypeVoid, ownedVar("c", m.Functions[0].Result), Expression{Op: "constant", Type: TypeI64, Value: "1"}))}
		}, "read-only"},
		{"no hosted metadata", func(m *Module) { m.Memory = "" }, "hosted"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := nativeControlModule()
			tc.edit(&m)
			err := Validate(m)
			if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
				t.Fatal(tc.diagnostic, err)
			}
		})
	}
	if !borrowedControlValueType(Function{}, NativeObjectType("native.hpp", "Object")) || scalarLoopValueType(Function{}, NativeObjectType("native.hpp", "Object")) {
		t.Fatal("native admission weakened generic copy proofs")
	}
	for _, typ := range []Type{TaskType(NativeObjectType("native.hpp", "Object")), RecordType([]RecordField{{Name: "c", Type: NativeObjectType("native.hpp", "Object")}}), NativeObjectType("../bad.hpp", "Object")} {
		if borrowedControlValueType(Function{}, typ) {
			t.Fatal("unsupported native/control shape", typ)
		}
	}
}
