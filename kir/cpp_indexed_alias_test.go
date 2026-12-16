package kir

import (
	"strings"
	"testing"
)

func TestCPPIndexedAliasStorage(t *testing.T) {
	for _, mode := range []string{"c-array-ref", "const-c-array-ref", "c-array-pointer", "const-c-array-pointer", "c-array-rvalue", "const-c-array-rvalue"} {
		t.Run(mode, func(t *testing.T) {
			m := cArrayAliasModule(mode)
			f := &m.Functions[0]
			f.Body[1].Value.Arguments[0].Arguments[1] = ownedVar("row", TypeU32)
			f.Body = []Statement{f.Body[0], ownedDeclare("row", effectConstant(1)), f.Body[1]}
			f.Body[0].ReadOnly = strings.HasPrefix(mode, "const-")
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			cpp, err := EmitCPP(got)
			if err != nil {
				t.Fatal(err)
			}
			for _, fragment := range []string{"auto& kir_slot0 =", "-> auto& {", "kir_native_field_at_3_data(kir_receiver, kir_index0)", "if (slot < 3)"} {
				if !strings.Contains(string(cpp), fragment) {
					t.Fatalf("missing checked selection %q", fragment)
				}
			}
		})
	}
}

func TestCPPIndexedAliasRejectsEmptyStorage(t *testing.T) {
	m := aliasParameterModule("const-lvalue")
	empty := ArrayType(0, TypeU32)
	slot := Expression{Op: "array-index", Type: TypeU32, Arguments: []Expression{ownedVar("items", empty), ownedVar("i", TypeU32)}}
	m.Functions[0].Body = []Statement{
		ownedDeclare("items", Expression{Op: "array-new", Type: empty}),
		ownedDeclare("i", effectConstant(0)),
		ownedReturn(ownedCall("read_slot", TypeU32, slot)),
	}
	if cpp, err := EmitCPP(m); err == nil || len(cpp) != 0 {
		t.Fatal("borrowed from empty storage")
	}
}

func TestCPPIndexedAliasSelectionOrder(t *testing.T) {
	m := aliasParameterModule("lvalue")
	next := Function{Name: "Next", Symbol: "next_index", Result: TypeU32, Body: []Statement{ownedReturn(effectConstant(0))}}
	later := Function{Name: "Later", Symbol: "later_value", Result: TypeU32, Body: []Statement{ownedReturn(effectConstant(5))}}
	m.Functions = append(m.Functions, next, later)
	m.Functions[1].Parameters = append(m.Functions[1].Parameters, Value{Name: "delta", Type: TypeU32})
	array := ArrayType(1, TypeU32)
	slot := Expression{Op: "array-index", Type: TypeU32, Arguments: []Expression{ownedVar("items", array), ownedCall(next.Symbol, TypeU32)}}
	m.Functions[0].Body = []Statement{
		ownedDeclare("items", Expression{Op: "array-new", Type: array, Arguments: []Expression{effectConstant(4)}}),
		ownedReturn(ownedCall("read_slot", TypeU32, slot, ownedCall(later.Symbol, TypeU32))),
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	_, body, ok := strings.Cut(string(cpp), "auto& kir_slot0 =")
	if !ok {
		t.Fatal("dynamic argument was not bound by reference")
	}
	selection, _, ok := strings.Cut(body, "auto kir_operand1 = later_value()")
	if !ok || strings.Count(selection, "next_index()") != 1 || !strings.Contains(selection, "kir_array_at(kir_receiver, kir_index0)") {
		t.Fatalf("selection must occur once before the next operand: %s", body)
	}
}

func TestCPPIndexedAliasMixedModes(t *testing.T) {
	m := cArrayAliasModule("c-array-ref")
	callee := &m.Functions[1]
	row := callee.Parameters[0].Type
	callee.Parameters = append(callee.Parameters,
		Value{Name: "other", Type: row, CPPAlias: "c-array-rvalue"},
		Value{Name: "view", Type: row, CPPAlias: "const-c-array-pointer"})
	entry := &m.Functions[0]
	call := entry.Body[1].Value
	project := func(index Expression) Expression {
		field := call.Arguments[0]
		field.Arguments = []Expression{field.Arguments[0], index}
		return field
	}
	call.Arguments = []Expression{
		project(ownedVar("i", TypeU32)),
		project(ownedCall("next_row", TypeU32)),
		project(ownedVar("i", TypeU32)),
	}
	entry.Body = []Statement{entry.Body[0], ownedDeclare("i", effectConstant(0)), entry.Body[1]}
	m.Functions = append(m.Functions, Function{Name: "NextRow", Symbol: "next_row", Result: TypeU32, Body: []Statement{ownedReturn(effectConstant(1))}})
	code, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	body := string(code)
	for _, step := range []string{"auto& kir_slot0 =", "auto& kir_slot1 =", "kir_index0 = static_cast<std::uint64_t>(next_row())", "auto& kir_slot2 =", "read_slot(kir_slot0, static_cast<std::type_identity_t<std::uint32_t[2]>&&>(kir_slot1), &(kir_slot2))"} {
		_, rest, ok := strings.Cut(body, step)
		if !ok {
			t.Fatalf("missing or reordered argument %q", step)
		}
		body = rest
	}
}

func TestCPPIndexedAliasRejectsArrayTemporary(t *testing.T) {
	for _, mode := range []string{"c-array-rvalue", "const-c-array-rvalue"} {
		m := cArrayAliasModule(mode)
		row := m.Functions[1].Parameters[0].Type
		m.Functions[0].Body[1].Value.Arguments[0] = Expression{Op: "array-new", Type: row, Arguments: []Expression{effectConstant(1), effectConstant(2)}}
		if out, err := EmitCPP(m); err == nil || len(out) != 0 {
			t.Fatalf("temporary std::array accepted for %s", mode)
		}
	}
}
