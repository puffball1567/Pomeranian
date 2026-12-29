package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestLazyOwnerTemporaryShapes(t *testing.T) {
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	owner := OwnedScalarType(TypeI64)
	bounded := BoundedBoxType(TypeI64)
	record := RecordType([]RecordField{{"p", owner}, {"tag", TypeI64}})
	for _, typ := range []Type{owner, bounded, record} {
		p := ownedVar("p", typ)
		factory := ownedCall("make", typ)
		for _, arg := range []Expression{p, factory, selectValue(effectBool(true), p, factory)} {
			call := ownedCall("read", TypeI64, arg)
			if !conditionalBoxArgument(call) || validateSelect(selectValue(effectBool(true), call, zero)) != nil {
				t.Fatal("checked temporary argument rejected", typ, arg.Op)
			}
			if conditionalBoxArgument(arg) {
				t.Fatal("bare owner treated as copyable", typ)
			}
		}
	}
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		typ := OwnedScalarType(element)
		constant := Expression{Op: "constant", Type: element, Value: "1"}
		if element == TypeBool {
			constant.Value = "true"
		}
		allocation := Expression{Op: "owned-new", Type: typ, Arguments: []Expression{constant}}
		read := Expression{Op: "owned-read", Type: element, Arguments: []Expression{selectValue(effectBool(true), allocation, allocation)}}
		m := Module{Version: Version, Name: "lazy_temporary", Entry: "entry", Memory: MemoryHosted, Functions: []Function{{Name: "Entry", Symbol: "entry", ExportC: true, Result: element, Body: []Statement{ownedReturn(selectValue(effectBool(true), read, constant))}}}}
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(element, err)
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(element, err)
		}
		again, _, err := Encode(decoded)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("temporary-owner transport", element, err)
		}
		if _, err := EmitCPP(decoded); err != nil {
			t.Fatal(element, err)
		}
	}
	for _, arg := range []Expression{
		{Op: "record-field", Name: "p", Type: owner},
		{Op: "record-field", Name: "native", Type: NativeObjectType("native.hpp", "Owner")},
		{Op: "ref-new", Type: ScalarRefType(TypeI64)},
		{Op: "intrinsic", Type: owner, Intrinsic: CPPMoveIntrinsic},
	} {
		if conditionalOwnerArgument(ownedCall("read", TypeI64, arg), 0, arg) {
			t.Fatal("unproved owner argument accepted", arg)
		}
	}
	poolTemporary := Expression{Op: "bounded-new", Type: bounded, Arguments: []Expression{effectConstant(1)}}
	if !conditionalOwnerArgument(Expression{Op: "bounded-has"}, 0, poolTemporary) || !conditionalOwnerArgument(Expression{Op: "bounded-read"}, 0, poolTemporary) {
		t.Fatal("temporary pool observation rejected")
	}
	if conditionalOwnerArgument(Expression{Op: "bounded-write"}, 0, poolTemporary) {
		t.Fatal("stable pool update receiver requirement lost")
	}
}

func TestLazyBorrowKeepsTemporaryThroughLogicalChain(t *testing.T) {
	typ := BoundedBoxType(TypeI64)
	fresh := Expression{Op: "bounded-new", Type: typ, Arguments: []Expression{effectConstant(1)}}
	call := ownedCall("has", TypeBool, fresh)
	fs := map[string]Function{"has": {Symbol: "has", Result: TypeBool, Parameters: []Value{{Name: "p", Type: typ, Ownership: OwnershipBorrow}}}}
	for _, op := range []string{"&&", "||"} {
		chain := Expression{Op: "binary", Type: TypeBool, Operator: op, Arguments: []Expression{call, call}}
		code, err := emitCPPExpressionWithEffects(chain, nil, fs, nil)
		if err != nil || strings.Count(code, "has(kir_bounded_box<") != 2 || !strings.Contains(code, " "+op+" ") {
			t.Fatalf("temporary owner scope for %s: %v %s", op, err, code)
		}
	}
}

func TestLazyOwnerTemporaryMoveJoins(t *testing.T) {
	for _, typ := range []Type{OwnedScalarType(TypeI64), BoundedBoxType(TypeI64), RecordType([]RecordField{{"p", OwnedScalarType(TypeI64)}, {"tag", TypeI64}})} {
		p, q := ownedVar("p", typ), ownedVar("q", typ)
		for _, mode := range []OwnershipMode{OwnershipBorrow, OwnershipConsume} {
			functions := map[string]Function{"read": {Symbol: "read", Result: TypeI64, Parameters: []Value{{Name: "p", Type: typ, Ownership: mode}}}}
			for _, selected := range []bool{false, true} {
				arg := p
				if selected {
					arg = selectValue(effectBool(false), p, q)
				}
				e := selectValue(effectBool(true), ownedCall("read", TypeI64, arg), effectConstant(0))
				flow := ownershipFlow{types: map[string]Type{"p": typ, "q": typ}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
				if err := validateOwnershipValue(e, &flow, functions); err != nil {
					t.Fatal(typ, mode, selected, err)
				}
				if flow.moved["p"] != (selected || mode == OwnershipConsume) || flow.moved["q"] != selected {
					t.Fatal("temporary call lost nested transfer effects", typ, mode, selected, flow.moved)
				}
			}
		}
	}
}
