package kir

import (
	"bytes"
	"strings"
	"testing"
)

func borrowSwitchModule(element Type, subject Expression, outerRef bool) Module {
	m := fieldReferenceModule(element, "mutable")
	f := &m.Functions[2]
	declaration, view, result := f.Body[0], f.Body[1], f.Body[2]
	first := []Statement{view, scalarRefDeclaration("alias", ownedVar("view", view.Type)), ownedDiscard(*result.Value)}
	field := projectedField(ownedVar("r", declaration.Type), "owner", OwnedScalarType(element))
	last := []Statement{{Op: "record-set", Name: "r", Type: declaration.Type, Fields: []string{"tag"}, Value: ptrExpression(Expression{Op: "constant", Type: TypeI64, Value: "4"})}}
	if outerRef {
		first = []Statement{ownedDiscard(*result.Value)}
		last = []Statement{ownedDiscard(ownedRead(field))}
	}
	dispatch := Statement{Op: "switch", Value: &subject, Cases: []SwitchCase{{Values: []Expression{subject}, Body: first, Fallthrough: true}, {Default: true, Body: last}}}
	if outerRef {
		f.Body = []Statement{declaration, view, dispatch, result}
	} else {
		f.Body = []Statement{declaration, dispatch, ownedReturn(ownedRead(field))}
	}
	return m
}

func TestBorrowSwitchTransport(t *testing.T) {
	for _, element := range ownedTestTypes {
		for _, subject := range []Expression{effectConstant(1), effectBool(true), {Op: "string-literal", Type: TypeString, Value: "6b657900"}} {
			for _, outerRef := range []bool{false, true} {
				m := borrowSwitchModule(element, subject, outerRef)
				data, _, err := Encode(m)
				if err != nil {
					t.Fatal(element, subject.Type, outerRef, err)
				}
				decoded, err := Decode(data)
				if err != nil {
					t.Fatal(err)
				}
				again, _, err := Encode(decoded)
				if err != nil || !bytes.Equal(data, again) {
					t.Fatal("switch transport", err)
				}
				cpp, err := EmitCPP(decoded)
				if err != nil || !strings.Contains(string(cpp), "[[fallthrough]]") {
					t.Fatal("case scope emission", err)
				}
			}
		}
	}
}

func TestBorrowSwitchOuterInvariants(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	p := ownedVar("p", owner)
	admit := func(s Statement) error {
		return validateControlValues(Function{}, s, borrowedControlValueType, "switch")
	}
	base := func() Statement {
		return Statement{Op: "switch", Value: ptrExpression(effectConstant(1)), Cases: []SwitchCase{{Values: []Expression{effectConstant(1)}}, {Default: true}}}
	}
	subject := base()
	subject.Value = ptrExpression(ownedCall("take", TypeU32, p))
	if err := admit(subject); err != nil {
		t.Fatal("subject consumption must use flow validation", err)
	}
	label := base()
	label.Cases[0].Values = []Expression{ownedCall("take", TypeU32, p)}
	if err := admit(label); err != nil {
		t.Fatal("label consumption must use flow validation", err)
	}
	for _, body := range [][]Statement{
		{ownedDeclare("moved", p)},
		{ownedDiscard(ownedCall("take", TypeVoid, p)), {Op: "break"}},
		{{Op: "if", Condition: ptrExpression(effectBool(true)), Then: []Statement{ownedDeclare("moved", p), {Op: "return"}}}},
		{{Op: "while", Condition: ptrExpression(effectBool(false)), Body: []Statement{ownedDeclare("moved", p)}}},
		{ownedAssign("p", selectValue(effectBool(true), p, ownedNew(Expression{Op: "constant", Type: TypeI64, Value: "0"})))},
	} {
		s := base()
		s.Cases[0].Body = body
		if err := admit(s); err != nil {
			t.Fatal("body transfer must use flow validation", err)
		}
	}
	// A local owner in a case is independent of the switch's outer state.
	local := base()
	local.Cases[0].Body = []Statement{ownedDeclare("local", ownedNew(Expression{Op: "constant", Type: TypeI64, Value: "1"})), ownedAssign("p", ownedVar("local", owner)), {Op: "break"}}
	if err := admit(local); err != nil {
		t.Fatal("case-local incoming replacement rejected", err)
	}
}

func TestBorrowSwitchReferencesAndPriorMoves(t *testing.T) {
	m := borrowSwitchModule(TypeI64, effectConstant(1), true)
	f := &m.Functions[2]
	typ := f.Body[0].Type
	field := projectedField(ownedVar("r", typ), "owner", OwnedScalarType(TypeI64))
	f.Body[2].Cases[1].Body = []Statement{ownedDiscard(ownedWrite(field, Expression{Op: "constant", Type: TypeI64, Value: "9"}))}
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "live read-only reference") {
		t.Fatal("outer view lost protection across cases", err)
	}
	m = borrowSwitchModule(TypeI64, effectConstant(1), false)
	f = &m.Functions[2]
	f.Body = append(f.Body[:1], append([]Statement{ownedDeclare("taken", ownedVar("r", typ))}, f.Body[1:]...)...)
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "used after consume") {
		t.Fatal("dispatch reset outer moved state", err)
	}
}

func TestBorrowSwitchLocalReturn(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	n := ownedVar("n", TypeI64)
	make := Function{Name: "Make", Symbol: "make", Parameters: []Value{{Name: "n", Type: TypeI64}}, Result: owner, Body: []Statement{{Op: "switch", Value: &n, Cases: []SwitchCase{{Default: true, Body: []Statement{ownedDeclare("local", ownedNew(n)), ownedReturn(ownedVar("local", owner))}}}}}}
	m := Module{Version: Version, Name: "switch_factory", Memory: MemoryHosted, Entry: "entry", Functions: []Function{make, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedDeclare("result", ownedCall("make", owner, Expression{Op: "constant", Type: TypeI64, Value: "42"})), ownedReturn(ownedRead(ownedVar("result", owner)))}}}}
	if _, err := EmitCPP(m); err != nil {
		t.Fatal("returned local owner lost scope", err)
	}
}
