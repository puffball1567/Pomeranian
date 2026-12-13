package kir

import (
	"bytes"
	"strings"
	"testing"
)

func borrowLoopModule(element Type, outerRef bool) Module {
	m := fieldReferenceModule(element, "mutable")
	f := &m.Functions[2]
	declaration, view, result := f.Body[0], f.Body[1], f.Body[2]
	loop := Statement{Op: "while", Condition: ptrExpression(effectBool(false))}
	if outerRef {
		loop.Body = []Statement{ownedDiscard(*result.Value), {Op: "break"}}
		f.Body = []Statement{declaration, view, loop, result}
	} else {
		loop.Body = []Statement{view, ownedDiscard(*result.Value), {Op: "continue"}}
		field := projectedField(ownedVar("r", declaration.Type), "owner", OwnedScalarType(element))
		f.Body = []Statement{declaration, loop, ownedReturn(ownedRead(field))}
	}
	return m
}

func TestBorrowLoopsTransport(t *testing.T) {
	for _, element := range ownedTestTypes {
		for _, outerRef := range []bool{false, true} {
			m := borrowLoopModule(element, outerRef)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(element, outerRef, err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(decoded)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("loop transport", err)
			}
			if _, err := EmitCPP(decoded); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestBorrowLoopsOuterInvariants(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	p := ownedVar("p", owner)
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	consume := ownedDiscard(ownedCall("take", TypeVoid, p))
	for _, body := range [][]Statement{
		{ownedDeclare("moved", p)},
		{consume, {Op: "break"}},
		{consume, {Op: "continue"}},
		{{Op: "if", Condition: ptrExpression(effectBool(true)), Then: []Statement{consume, {Op: "return"}}}},
		{{Op: "while", Condition: ptrExpression(effectBool(false)), Body: []Statement{consume}}},
		{ownedAssign("p", selectValue(effectBool(true), p, ownedNew(zero)))},
		{ownedReturn(p)},
	} {
		loop := Statement{Op: "while", Condition: ptrExpression(effectBool(false)), Body: body}
		if err := validateLoopValues(Function{}, loop, borrowedControlValueType); err != nil {
			t.Fatal("body transfers must use the backedge analysis", err)
		}
	}
	// Fresh/local replacements are admitted; flow checks every continuing path.
	local := ownedVar("local", owner)
	loop := Statement{Op: "while", Condition: ptrExpression(effectBool(false)), Body: []Statement{ownedDeclare("local", ownedNew(zero)), ownedAssign("p", local), {Op: "continue"}}}
	if err := validateLoopValues(Function{}, loop, borrowedControlValueType); err != nil {
		t.Fatal("iteration-local transfer rejected", err)
	}
}

func TestBorrowLoopsReferencesAndMoves(t *testing.T) {
	m := borrowLoopModule(TypeI64, true)
	f := &m.Functions[2]
	typ := f.Body[0].Type
	field := projectedField(ownedVar("r", typ), "owner", OwnedScalarType(TypeI64))
	f.Body[2].Body = []Statement{ownedDiscard(ownedWrite(field, Expression{Op: "constant", Type: TypeI64, Value: "3"}))}
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "live read-only reference") {
		t.Fatal("outer view lost protection in loop", err)
	}
	m = borrowLoopModule(TypeI64, false)
	f = &m.Functions[2]
	// The stored view ends at its inner block, allowing later metadata updates.
	view := f.Body[1].Body[0]
	value := Expression{Op: "constant", Type: TypeI64, Value: "4"}
	f.Body[1].Body = []Statement{{Op: "block", Body: []Statement{view}}, {Op: "record-set", Name: "r", Type: typ, Fields: []string{"tag"}, Value: &value}, {Op: "continue"}}
	if err := Validate(m); err != nil {
		t.Fatal("iteration view scope did not end", err)
	}
}

func TestBorrowLoopsKeepOtherCapabilitiesClosed(t *testing.T) {
	f := Function{}
	for _, typ := range []Type{TaskType(TypeString), TaskType(TaskType(TypeI64))} {
		if borrowedControlValueType(f, typ) {
			t.Fatal("unmodeled loop capability admitted", typ)
		}
	}
	for _, typ := range []Type{OwnedScalarType(TypeI64), ScalarRefType(TypeI64), BoundedBoxType(TypeI64), NativeObjectType("native.hpp", "Object"), SharedBoxType(TypeI64), WeakBoxType(TypeI64)} {
		if !borrowedControlValueType(f, typ) || scalarLoopValueType(f, typ) {
			t.Fatal("loop admission weakened copy/constraint proofs", typ)
		}
	}
}

func TestBorrowLoopsFormerScalarBoundaries(t *testing.T) {
	for _, kind := range []string{"local", "read", "condition"} {
		m := scalarWhileModule()
		m.Memory = MemoryHosted
		loop := &m.Functions[0].Body[1]
		switch kind {
		case "local":
			loop.Body = []Statement{ownedDeclare("owner", ownedNew(ownedVar("x", TypeU32)))}
		case "read":
			loop.Body = []Statement{ownedAssign("x", ownedRead(ownedNew(ownedVar("x", TypeU32))))}
		case "condition":
			loop.Condition = ptrExpression(ownedRead(ownedNew(effectBool(true))))
		}
		if _, _, err := Encode(m); err != nil {
			t.Fatal("newly admitted loop shape", kind, err)
		}
		if _, err := EmitCPP(m); err != nil {
			t.Fatal(kind, err)
		}
	}
}
