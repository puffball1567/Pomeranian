package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestCPPAliasIndexSchedule(t *testing.T) {
	m := temporaryMemberModule("c-array-ref", true)
	body := m.Functions[0].Body
	i := ownedVar("i", TypeU32)
	body[0] = ownedDeclare("i", effectConstant(4))
	body[1].Value.Arguments[1] = effectBinary("%", TypeU32, i, effectConstant(2))
	original, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	out, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	after, _, err := Encode(m)
	if err != nil || !bytes.Equal(original, after) {
		t.Fatal("scheduling modified KIR")
	}
	code := string(out)
	const remainder = "std::uint32_t(l0) % std::uint32_t(2LL)"
	calc := strings.Index(code, remainder)
	makeFrame := strings.Index(code, "kir_lifetime_l2 = make_frame()")
	check := strings.Index(code, "kir_native_field_at_2_items(kir_receiver, kir_index0)")
	if calc < 0 || makeFrame <= calc || check <= makeFrame || strings.Count(code, remainder) != 1 {
		t.Fatalf("expected one calculation, then factory and checked selection:\n%s", code)
	}
}

func TestCPPAliasIndexDependencies(t *testing.T) {
	index := ownedVar("bits", TypeU32)
	parameter := Value{Name: "bits", Type: TypeU32}
	mutable := parameter
	mutable.CPPAlias = "lvalue"
	borrowed := parameter
	borrowed.Ownership = OwnershipBorrow
	ref := ownedDeclare("alias", index)
	ref.CPPAlias = "lvalue"
	calc := func(op string, d Expression) Expression { return effectBinary(op, TypeU32, index, d) }
	mod := calc("%", effectConstant(3))
	for _, tc := range []struct {
		name             string
		input            Value
		prefix           []Statement
		selector         Expression
		factoryUsesInput bool
		want             bool
	}{
		{"unsigned remainder", parameter, nil, mod, false, true},
		{"unsigned quotient", parameter, nil, calc("/", effectConstant(7)), false, true},
		{"read before selection", parameter, []Statement{ownedDeclare("low", calc("&", effectConstant(1)))}, mod, false, true},
		{"nonliteral divisor", parameter, nil, calc("%", index), false, false},
		{"zero divisor", parameter, nil, calc("%", effectConstant(0)), false, false},
		{"divisor truncated to zero", parameter, nil, calc("/", Expression{Op: "constant", Type: TypeConstInt, Value: "4294967296"}), false, false},
		{"alias parameter", mutable, nil, mod, false, false},
		{"borrow parameter", borrowed, nil, mod, false, false},
		{"alias of input", parameter, []Statement{ref}, mod, false, false},
		{"factory takes input", parameter, nil, mod, true, false},
		{"earlier call takes input", parameter, []Statement{ownedDeclare("seen", ownedCall("touch", TypeU32, index))}, mod, false, false},
		{"assignment barrier", parameter, []Statement{ownedAssign("bits", effectConstant(2))}, mod, false, false},
		{"call inside index", parameter, nil, effectBinary("%", TypeU32, ownedCall("get", TypeU32), effectConstant(2)), false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := temporaryMemberModule("c-array-ref", true).Functions[0].Body[1]
			s.Value.Arguments[1] = tc.selector
			if tc.factoryUsesInput {
				s.Value.Arguments[0].Arguments = []Expression{index}
			}
			body := append(tc.prefix, s)
			out := cppScheduleAliasIndices([]Value{tc.input}, body)
			if (len(out) == len(body)+1) != tc.want || s.Value.Arguments[1].Op != "binary" {
				t.Fatal("incorrect scheduling or source changed")
			}
			if tc.want && (!out[len(out)-2].ReadOnly || out[len(out)-1].Value.Arguments[1].Name != out[len(out)-2].Name) {
				t.Fatal("missing staged index binding")
			}
		})
	}
}

func TestCPPAliasIndexMultipleDimensions(t *testing.T) {
	frame := temporaryMemberModule("c-array-ref", true).Functions[0].Body[1].Value.Arguments[0]
	input := ownedVar("bits", TypeU32)
	row := effectBinary("%", TypeU32, input, effectConstant(2))
	col := effectBinary("%", TypeU32, input, effectConstant(3))
	selection := Expression{Op: "native-struct-array-read", Name: "items", Type: TypeU32, Arguments: []Expression{frame, row, col}}
	alias := ownedDeclare("slot", selection)
	alias.CPPAlias, alias.ReadOnly = "lvalue", true
	args := []Value{{Name: "bits", Type: TypeU32}}
	// KIR names are not restricted to source-language identifiers.
	body := []Statement{ownedDeclare("@index0", effectConstant(1)), alias}
	out := cppScheduleAliasIndices(args, body)
	if len(out) != 4 || out[1].Name == out[0].Name || out[1].Name == out[2].Name {
		t.Fatalf("invalid staged declarations: %v", out)
	}
	for j := 1; j <= 2; j++ {
		if out[3].Value.Arguments[j].Name != out[j].Name || selection.Arguments[j].Op != "binary" ||
			out[j].Value.Arguments[1].Value != selection.Arguments[j].Arguments[1].Value {
			t.Fatalf("changed dimension %d", j)
		}
	}
	// The first index may change the value consumed by the second.
	selection.Arguments[1] = ownedCall("touch", TypeU32, input)
	if got := cppScheduleAliasIndices(args, body); len(got) != len(body) {
		t.Fatal("crossed a sibling index with potential reference effects")
	}
}

func TestCPPAliasIndexNestedMember(t *testing.T) {
	temp := temporaryMemberModule("c-array-ref", true).Functions[0].Body[1]
	i := ownedVar("i", TypeU32)
	temp.Value.Arguments[1] = effectBinary("%", TypeU32, i, effectConstant(2))
	// A projected field can follow an array selection on a returned object.
	parent := *temp.Value
	parent.Op = "native-struct-array-read"
	parent.Type = Type(`native-struct:Cell:[{"name":"value","type":"u32"}]`)
	parent.Arguments[0].Type = Type(`native-struct:Container:[{"name":"items","type":"array:2:native-struct:Cell:[{\"name\":\"value\",\"type\":\"u32\"}]"}]`)
	field := Expression{Op: "native-struct-read", Type: TypeU32, Name: "value", Arguments: []Expression{parent}}
	s := ownedDeclare("slot", field)
	s.CPPAlias, s.ReadOnly = "lvalue", true
	out := cppScheduleAliasIndices([]Value{{Name: "i", Type: TypeU32}}, []Statement{s})
	if len(out) != 2 || out[1].Value.Name != "value" || out[1].Value.Arguments[0].Arguments[1].Name != out[0].Name || parent.Arguments[1].Op != "binary" {
		t.Fatal("nested selection not preserved")
	}
}
