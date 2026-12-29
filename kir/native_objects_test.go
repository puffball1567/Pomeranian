package kir

import (
	"strings"
	"testing"
)

func nativeObjectModule() Module {
	owner := NativeObjectType("native_counter.hpp", "native_fixture::Counter")
	contract := func(op, symbol string) *ForeignCPP {
		return &ForeignCPP{Header: "native_counter.hpp", Symbol: symbol, ObjectOperation: op, Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Synchronous nonescaping move-only counter fixture."}
	}
	return Module{Version: Version, Name: "native", Memory: MemoryHosted, Entry: "result", Functions: []Function{
		{Name: "Create", Symbol: "create", Result: owner, ForeignCPP: contract("constructor", "native_fixture::Counter")},
		{Name: "Read", Symbol: "read", Parameters: []Value{{Name: "self", Type: owner}}, Result: TypeI64, ForeignCPP: contract("const-method", "read")},
		{Name: "Add", Symbol: "add", Parameters: []Value{{Name: "self", Type: owner}, {Name: "n", Type: TypeI64}}, Result: TypeVoid, ForeignCPP: contract("method", "add")},
		{Name: "Pass", Symbol: "pass", Parameters: []Value{{Name: "self", Type: owner}}, Result: owner, Body: []Statement{ownedReturn(ownedVar("self", owner))}},
		{Name: "result", Symbol: "result", ExportC: true, Result: TypeI64, Body: []Statement{ownedDeclare("c", ownedCall("create", owner)), ownedReturn(ownedCall("read", TypeI64, ownedVar("c", owner)))}},
	}}
}

func TestNativeObjectOwnership(t *testing.T) {
	m := nativeObjectModule()
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	inferred := InferOwnership(m)
	for i, want := range map[int]OwnershipMode{1: OwnershipBorrow, 2: OwnershipBorrowMut, 3: OwnershipConsume} {
		if got := inferred.Functions[i].Parameters[0].Ownership; got != want {
			t.Fatalf("function %d: %s, want %s", i, got, want)
		}
	}
	owner := m.Functions[0].Result
	if !isMoveOnly(owner) || validArrayElementType(owner) || functionValueSlot(owner) || libraryValue(owner) || isRecord(RecordType([]RecordField{{"c", owner}})) {
		t.Fatal("native owner escaped storage restrictions")
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"kir_native_owner<native_fixture::Counter>", "std::in_place", "::*)() const noexcept", "::*)(std::int64_t) noexcept"} {
		if !strings.Contains(string(cpp), expected) {
			t.Fatalf("missing %q", expected)
		}
	}
	if _, err := EmitGo(m, "generated"); err == nil {
		t.Fatal("native owners lowered to Go")
	}
}

func TestNativeObjectRejections(t *testing.T) {
	for name, mutate := range map[string]func(*Module){
		"no hosted":         func(m *Module) { m.Memory = "" },
		"wrong class":       func(m *Module) { m.Functions[0].ForeignCPP.Symbol = "other::Counter" },
		"wrong header":      func(m *Module) { m.Functions[0].ForeignCPP.Header = "other.hpp" },
		"unknown operation": func(m *Module) { m.Functions[0].ForeignCPP.ObjectOperation = "delete" },
		"throwing C linkage": func(m *Module) {
			m.Functions[0].ForeignCPP.NoThrow = false
			m.Functions[0].ForeignCPP.LanguageLinkage = "c"
		},
		"escaping":               func(m *Module) { m.Functions[1].ForeignCPP.NoEscape = false },
		"pure":                   func(m *Module) { m.Functions[1].ForeignCPP.Effects = "pure" },
		"untrusted":              func(m *Module) { m.Functions[1].ForeignCPP.TrustReason = " " },
		"mutable read":           func(m *Module) { m.Functions[1].Parameters[0].Ownership = OwnershipBorrowMut },
		"read-only write":        func(m *Module) { m.Functions[2].Parameters[0].Ownership = OwnershipBorrow },
		"consuming write":        func(m *Module) { m.Functions[2].Parameters[0].Ownership = OwnershipConsume },
		"qualified method":       func(m *Module) { m.Functions[1].ForeignCPP.Symbol = "Counter::read" },
		"additional modes":       func(m *Module) { m.Functions[0].ForeignCPP.ResultPassing = "value" },
		"no receiver":            func(m *Module) { m.Functions[1].Parameters = nil },
		"ordinary free function": func(m *Module) { m.Functions[1].ForeignCPP.ObjectOperation = "" },
		"export owner":           func(m *Module) { m.Functions[3].ExportC = true },
		"default owner":          func(m *Module) { m.Functions[4].Body[0].Value = nil },
		"after move": func(m *Module) {
			f := &m.Functions[4]
			typ := m.Functions[0].Result
			f.Body = append(f.Body[:1], ownedDeclare("taken", ownedCall("pass", typ, ownedVar("c", typ))), f.Body[1])
		},
		"const mutation": func(m *Module) {
			f := &m.Functions[4]
			f.Body[0].ReadOnly = true
			call := ownedCall("add", TypeVoid, ownedVar("c", m.Functions[0].Result), Expression{Op: "constant", Type: TypeI64, Value: "1"})
			f.Body = append(f.Body[:1], Statement{Op: "discard", Value: &call}, f.Body[1])
		},
	} {
		t.Run(name, func(t *testing.T) {
			m := nativeObjectModule()
			mutate(&m)
			if err := Validate(m); err == nil {
				t.Fatal("invalid native owner accepted")
			}
		})
	}
	for _, typ := range []Type{
		NativeObjectType("../x.hpp", "Counter"), NativeObjectType("x.hpp", "Counter<int>"),
		`cpp-owned:{"symbol":"Counter","header":"x.hpp"}`, `cpp-owned:{"header":"x.hpp","symbol":"Counter","extra":1}`,
	} {
		if isNativeObject(typ) {
			t.Fatalf("invalid descriptor accepted: %s", typ)
		}
	}
}

func TestNativeObjectPrivateSignaturesAndSequencing(t *testing.T) {
	m := nativeObjectModule()
	owner := m.Functions[0].Result
	m.Functions = []Function{
		{Name: "Unused", Symbol: "unused", Parameters: []Value{{Name: "c", Type: owner}}, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}},
		{Name: "result", Symbol: "result", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}},
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cpp), `#include "native_counter.hpp"`) {
		t.Fatal("private native signature omitted its header")
	}
	if _, err := EmitGo(m, "generated"); err == nil {
		t.Fatal("unused native signature bypassed target check")
	}
	m.Functions = append(m.Functions, Function{Name: "CValue", Symbol: "cvalue", Result: TypeI64, ForeignCPP: &ForeignCPP{Header: "native_counter.hpp", Symbol: "c_value", LanguageLinkage: "c", Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "C scalar fixture."}})
	if err := Validate(m); err == nil {
		t.Fatal("native type header accepted C linkage")
	}
	read := ownedCall("read", TypeI64, ownedVar("c", owner))
	if scalarSequenceArgument(read) || !cppValueSequenceArgument(read) || cppValueSequenceArgument(ownedVar("c", owner)) {
		t.Fatal("native call staging copied an owner or relaxed conditional ownership")
	}
	conditional := Expression{Op: "select", Type: TypeI64, Arguments: []Expression{{Op: "constant", Type: TypeBool, Value: "true"}, read, {Op: "constant", Type: TypeI64, Value: "0"}}}
	if err := validateSelect(conditional); err != nil {
		t.Fatal("stable native scalar branch rejected", err)
	}
	conditional.Arguments[1].Arguments[0] = Expression{Op: "record-field", Name: "native", Type: owner}
	if err := validateSelect(conditional); err == nil {
		t.Fatal("conditional native field accepted without a lifetime proof")
	}
}
