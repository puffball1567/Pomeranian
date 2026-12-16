package kir

import (
	"strings"
	"testing"
)

func TestCPPScalarBorrowLifetime(t *testing.T) {
	module := func() Module {
		m := cppScalarNewModule()
		m.Memory = MemoryHosted
		box := ownedVar("box", OwnedScalarType(TypeU32))
		alias := ownedVar("alias", TypeU32)
		m.Functions[0].Body = []Statement{
			ownedDeclare("box", ownedNew(effectConstant(1))),
			{Op: "declare", Name: "alias", Type: TypeU32, CPPAlias: cppScalarNew, Value: ptrExpression(effectConstant(41))},
			ownedDiscard(ownedWrite(box, effectBinary("+", TypeU32, ownedRead(box), alias))),
			scalarDelete("alias"),
			ownedReturn(ownedRead(box)),
		}
		return m
	}
	raw, _, err := Encode(module())
	if err != nil {
		t.Fatal(err)
	}
	m, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	code, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	text := string(code)
	write, release := strings.Index(text, "(l0).write("), strings.Index(text, "delete l1;")
	if write < 0 || release < write || !strings.Contains(text[release:], "(l0).read()") {
		t.Fatal("expected an update, raw release and subsequent Box read")
	}
	for name, edit := range map[string]func([]Statement){
		"fresh box":       func(b []Statement) { b[2] = ownedDiscard(ownedRead(ownedNew(effectConstant(1)))) },
		"read after move": func(b []Statement) { b[2] = ownedDeclare("newBox", ownedVar("box", b[0].Type)) },
		"missing delete":  func(b []Statement) { b[3] = b[2] },
		"late write":      func(b []Statement) { b[2], b[3] = b[3], b[2] },
	} {
		t.Run(name, func(t *testing.T) {
			bad := module()
			edit(bad.Functions[0].Body)
			if data, err := EmitCPP(bad); err == nil || len(data) != 0 {
				t.Fatal("invalid borrow produced C++")
			}
		})
	}
}

func TestCPPScalarBorrowOperands(t *testing.T) {
	flow := cppScalarFlow{live: cppScalarOwners{"word": true}}
	callees := map[string]Function{"index": {Throws: true}, "external": {ForeignCPP: &ForeignCPP{}}}
	x := ownedVar("word", TypeU32)
	a := ownedVar("samples", DynamicArrayType(TypeU32))
	boxes := ownedVar("boxes", DynamicArrayType(OwnedScalarType(TypeU32)))
	box := ownedVar("value", OwnedScalarType(TypeU32))
	result := dynamicArrayResult(TypeU32)
	index := ownedCall("index", TypeU32)
	external := ownedCall("external", TypeU32)
	for _, e := range []Expression{
		ownedRead(box), ownedWrite(box, x),
		{Op: "dynamic-box-reserve", Type: TypeBool, Arguments: []Expression{boxes, x}},
		{Op: "dynamic-box-replace", Type: TypeBool, Arguments: []Expression{boxes, x, box}},
		{Op: "dynamic-len", Type: TypeI64, Arguments: []Expression{a}},
		{Op: "dynamic-box-capacity", Type: TypeI64, Arguments: []Expression{boxes}},
		{Op: "dynamic-read", Type: result, Arguments: []Expression{a, x}},
		{Op: "dynamic-box-read", Type: result, Arguments: []Expression{boxes, x}},
		{Op: "dynamic-box-write", Type: TypeBool, Arguments: []Expression{boxes, x, ownedRead(box)}},
		{Op: "sequence-at", Type: result, Arguments: []Expression{a, x}},
		{Op: "sequence-read-or", Type: TypeU32, Arguments: []Expression{a, x, x}},
	} {
		if err := flow.check(ownedDiscard(e), callees); err != nil {
			t.Errorf("%s: %v", e.Op, err)
		}
	}
	for _, e := range []Expression{
		a, boxes, box, ownedWrite(box, external),
		ownedRead(ownedCall("make", box.Type)),
		{Op: "dynamic-read", Type: result, Arguments: []Expression{a, index}},
		{Op: "dynamic-read", Type: result, Arguments: []Expression{ownedCall("make", a.Type), x}},
		{Op: "dynamic-box-read", Type: result, Arguments: []Expression{boxes, index}},
		{Op: "dynamic-box-write", Type: TypeBool, Arguments: []Expression{boxes, x, external}},
		{Op: "sequence-at-or", Type: TypeU32, Arguments: []Expression{a, x, external}},
		{Op: "dynamic-len", Type: TypeI64, Arguments: []Expression{{Op: "dynamic-append", Type: a.Type, Arguments: []Expression{a, x}}}},
	} {
		if flow.check(ownedDiscard(e), callees) == nil {
			t.Errorf("unchecked %s during scalar lifetime", e.Op)
		}
	}
}

func TestCPPScalarBorrowSiblings(t *testing.T) {
	typ := RecordType([]RecordField{{"owner", OwnedScalarType(TypeU32)}, {"values", DynamicArrayType(TypeU32)}, {"count", TypeU32}})
	flow := cppScalarFlow{live: cppScalarOwners{"word": true}}
	page := ownedVar("page", typ)
	for _, name := range []string{"owner", "values", "count"} {
		path := []ValueStep{{Field: name}}
		field := pathRead(page, path)
		for _, s := range []Statement{
			ownedDeclare("copy", field),
			{Op: "record-set", Type: typ, Name: "page", Fields: []string{name}, Value: &field},
			{Op: "value-set", Type: typ, Name: "page", Path: path, Value: &field},
		} {
			if err := flow.check(s, nil); (err == nil) != (name == "count") {
				t.Errorf("%s %s: %v", s.Op, name, err)
			}
		}
	}
}
