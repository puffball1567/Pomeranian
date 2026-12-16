package kir

import (
	"strings"
	"testing"
)

func TestCPPScalarWholeMoves(t *testing.T) {
	flow := cppScalarFlow{live: cppScalarOwners{"word": true}}
	box := OwnedScalarType(TypeU32)
	array := DynamicArrayType(box)
	page := RecordType([]RecordField{{"count", box}, {"items", array}, {"mask", TypeU32}})
	mixed := RecordType([]RecordField{{"count", box}, {"plain", DynamicArrayType(TypeU32)}})
	for _, typ := range []Type{box, array, page} {
		source := ownedVar("source", typ)
		for _, s := range []Statement{ownedDeclare("next", source), ownedAssign("target", source)} {
			if err := flow.check(s, nil); err != nil {
				t.Fatal(err)
			}
		}
	}
	for field, typ := range map[string]Type{"count": box, "items": array} {
		source := ownedVar("source", typ)
		for _, s := range []Statement{
			{Op: "record-set", Type: page, Name: "page", Fields: []string{field}, Value: &source},
			{Op: "value-set", Type: page, Name: "page", Path: []ValueStep{{Field: field}}, Value: &source},
		} {
			if err := flow.check(s, nil); err != nil {
				t.Fatal(err)
			}
		}
	}
	alias := ownedDeclare("alias", ownedVar("source", box))
	alias.CPPAlias = cppScalarNew
	for _, s := range []Statement{
		alias,
		ownedAssign("source", ownedVar("source", box)),
		ownedDeclare("next", ownedVar("source", mixed)),
		ownedDeclare("next", ownedVar("source", DynamicArrayType(TypeU32))),
		ownedDeclare("next", ownedNew(effectConstant(1))),
		ownedDeclare("next", ownedCall("make", array)),
		ownedDeclare("next", projectedField(ownedVar("p", page), "count", box)),
	} {
		if flow.check(s, nil) == nil {
			t.Errorf("unexpected move of %s from %s", s.Type, s.Value.Op)
		}
	}
}

func TestCPPScalarMoveConsumption(t *testing.T) {
	box := ownedVar("source", OwnedScalarType(TypeU32))
	values := ownedVar("values", DynamicArrayType(box.Type))
	for _, op := range []string{"dynamic-box-push", "dynamic-box-insert", "dynamic-box-replace"} {
		t.Run(op, func(t *testing.T) {
			args := []Expression{values}
			if op != "dynamic-box-push" {
				args = append(args, ownedVar("word", TypeU32))
			}
			action := Expression{Op: op, Type: TypeBool, Arguments: append(args, box)}
			m := cppScalarNewModule()
			m.Memory = MemoryHosted
			m.Functions[0].Body = []Statement{
				ownedDeclare("values", Expression{Op: "dynamic-new", Type: values.Type, Arguments: []Expression{ownedNew(effectConstant(1))}}),
				ownedDeclare("source", ownedNew(effectConstant(2))),
				{Op: "declare", Name: "word", Type: TypeU32, CPPAlias: cppScalarNew, Value: ptrExpression(effectConstant(9))},
				ownedDiscard(action),
				scalarDelete("word"),
				ownedReturn(effectConstant(42)),
			}
			code, err := EmitCPP(m)
			if err != nil || strings.Count(string(code), "std::move(l1)") != 1 {
				t.Fatalf("expected one source transfer: %v", err)
			}
			// Even an invalid index consumes the supplied owner.
			m.Functions[0].Body[5] = ownedReturn(ownedRead(box))
			if data, err := EmitCPP(m); err == nil || len(data) > 0 {
				t.Fatal("use after consumption emitted C++")
			}
		})
	}
}

func TestCPPScalarMoveOperands(t *testing.T) {
	flow := cppScalarFlow{live: cppScalarOwners{"word": true}}
	box := ownedVar("owner", OwnedScalarType(TypeU32))
	list := ownedVar("list", DynamicArrayType(box.Type))
	index := ownedCall("index", TypeU32)
	functions := map[string]Function{"index": {Throws: true}}
	for _, e := range []Expression{
		{Op: "dynamic-box-replace", Type: TypeBool, Arguments: []Expression{list, index, box}},
		{Op: "dynamic-box-insert", Type: TypeBool, Arguments: []Expression{list, index, box}},
		{Op: "dynamic-box-push", Type: TypeBool, Arguments: []Expression{list, ownedNew(effectConstant(1))}},
		{Op: "dynamic-box-push", Type: TypeBool, Arguments: []Expression{list, ownedVar("other", OwnedScalarType(TypeI64))}},
		{Op: "dynamic-box-push", Type: TypeBool, Arguments: []Expression{ownedCall("make", list.Type), box}},
		{Op: "dynamic-box-reserve", Type: TypeBool, Arguments: []Expression{list, index}},
		{Op: "dynamic-box-remove", Type: dynamicArrayResult(TypeU32), Arguments: []Expression{list, index}},
	} {
		if flow.check(ownedDiscard(e), functions) == nil {
			t.Errorf("unsafe arguments accepted for %s", e.Op)
		}
	}
}

func TestCPPScalarFreshOwnerInitializer(t *testing.T) {
	owner := OwnedScalarType(TypeU32)
	page := RecordType([]RecordField{{"count", owner}, {"mask", TypeU32}})
	e := Expression{Op: "record-new", Type: page, Fields: []string{"count", "mask"},
		Arguments: []Expression{ownedNew(effectConstant(7)), effectConstant(9)}}
	code := emitRecordExpression(e, []string{"makeBox()", "mask()"}, true)
	if !strings.HasSuffix(code, "{makeBox(), mask()}") {
		t.Fatal(code)
	}
	e.Fields[0], e.Fields[1] = e.Fields[1], e.Fields[0]
	e.Arguments[0], e.Arguments[1] = e.Arguments[1], e.Arguments[0]
	code = emitRecordExpression(e, []string{"mask()", "makeBox()"}, true)
	if strings.Count(code, "mask()") != 1 || strings.Count(code, "makeBox()") != 1 ||
		strings.Index(code, "mask()") > strings.Index(code, "makeBox()") {
		t.Fatal("field order changed", code)
	}
}
