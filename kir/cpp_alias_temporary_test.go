package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestCPPLocalAliasTemporaryTransport(t *testing.T) {
	for _, tc := range []struct {
		name, mode string
		readOnly   bool
		want       string
	}{
		{"const lvalue", "lvalue", true, "const std::uint32_t& l0 = static_cast<std::uint32_t>("},
		{"rvalue", "rvalue", false, "std::uint32_t&& l0 = static_cast<std::uint32_t>("},
		{"const rvalue", "rvalue", true, "const std::uint32_t&& l0 = static_cast<std::uint32_t>("},
		{"mutable lvalue", "lvalue", false, ""},
		{"const pointer", "pointer", true, ""},
		{"pointer", "pointer", false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := scalarWhileModule()
			temp := ownedDeclare("value", effectConstant(42))
			temp.CPPAlias, temp.ReadOnly = tc.mode, tc.readOnly
			m.Functions[0].Body = []Statement{temp, ownedReturn(ownedVar("value", TypeU32))}
			if tc.want == "" {
				if code, err := EmitCPP(m); err == nil || len(code) != 0 {
					t.Fatal("invalid temporary binding reached C++")
				}
				return
			}
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			cpp, err := EmitCPP(got)
			if err != nil || !strings.Contains(string(cpp), tc.want) || !strings.Contains(string(cpp), "@refcheck file") {
				t.Fatalf("missing typed materialization or reference checks: %v\n%s", err, cpp)
			}
		})
	}
}

func temporaryMemberModule(mode string, readOnly bool) Module {
	m := scalarWhileModule()
	frame := Type(`native-struct:Container:[{"name":"items","type":"array:2:array:3:u32"}]`)
	row := ArrayType(3, TypeU32)
	member := Expression{Op: "native-struct-array-ref", Name: "items", Type: row, Arguments: []Expression{ownedCall("make_frame", frame), ownedVar("i", TypeU32)}}
	alias := ownedDeclare("row", member)
	alias.CPPAlias, alias.ReadOnly = mode, readOnly
	m.Functions[0].Body = []Statement{
		ownedDeclare("i", effectConstant(1)), alias,
		ownedReturn(Expression{Op: "array-index", Type: TypeU32, Arguments: []Expression{ownedVar("row", row), effectConstant(1)}}),
	}
	m.Functions = append(m.Functions, Function{Name: "MakeFrame", Symbol: "make_frame", Result: frame,
		Body: []Statement{ownedReturn(Expression{Op: "native-struct-new", Type: frame})}})
	return m
}

func TestCPPLocalAliasTemporaryMembers(t *testing.T) {
	for _, tc := range []struct {
		mode            string
		readOnly, valid bool
	}{
		{"c-array-ref", true, true}, {"c-array-rvalue", false, true}, {"c-array-rvalue", true, true},
		{"c-array-ref", false, false}, {"c-array-pointer", true, false}, {"c-array-pointer", false, false},
		{"lvalue", true, false}, {"rvalue", false, false},
	} {
		m := temporaryMemberModule(tc.mode, tc.readOnly)
		if !tc.valid {
			if cpp, err := EmitCPP(m); err == nil || len(cpp) != 0 {
				t.Fatalf("invalid storage accepted for %s", tc.mode)
			}
			continue
		}
		before, _, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		cpp, err := EmitCPP(m)
		if err != nil {
			t.Fatal(err)
		}
		code := string(cpp)
		binding := "auto kir_lifetime_l1 = make_frame();"
		if tc.readOnly {
			binding = "const " + binding
		}
		_, rest, ok := strings.Cut(code, binding)
		if !ok || strings.Count(code, "= make_frame();") != 1 || !strings.Contains(rest, "kir_receiver = kir_lifetime_l1;") || !strings.Contains(rest, "kir_native_field_at_2_items(kir_receiver, kir_index0)") {
			t.Fatalf("missing enclosing storage before checked projection: %s", code)
		}
		after, _, err := Encode(m)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("projection rewrote the input KIR")
		}
	}
}

func TestCPPLocalAliasRejectsTemporaryStdArraySubscript(t *testing.T) {
	m := scalarWhileModule()
	literal := Expression{Op: "array-new", Type: ArrayType(1, TypeU32), Arguments: []Expression{effectConstant(1)}}
	item := ownedDeclare("item", Expression{Op: "array-index", Type: TypeU32, Arguments: []Expression{literal, effectConstant(0)}})
	item.CPPAlias, item.ReadOnly = "lvalue", true
	m.Functions[0].Body = []Statement{item, ownedReturn(ownedVar("item", TypeU32))}
	if cpp, err := EmitCPP(m); err == nil || len(cpp) != 0 {
		t.Fatal("temporary std::array subscript must not extend lifetime")
	}
}

func TestCPPLocalAliasTemporarySelectionOrder(t *testing.T) {
	m := temporaryMemberModule("c-array-rvalue", false)
	next := Function{Name: "Next", Symbol: "next_index", Result: TypeU32,
		Body: []Statement{ownedReturn(effectConstant(1))}}
	m.Functions = append(m.Functions, next)
	m.Functions[0].Body[1].Value.Arguments[1] = ownedCall(next.Symbol, TypeU32)
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	_, rest, bound := strings.Cut(string(cpp), "auto kir_lifetime_l1 = make_frame();")
	body, _, _ := strings.Cut(rest, "\n}")
	selection, _, checked := strings.Cut(body, "kir_native_field_at_2_items(kir_receiver, kir_index0)")
	if !bound || !checked || strings.Count(selection, "next_index()") != 1 ||
		strings.Count(body, "next_index()") != 1 {
		t.Fatalf("expected a single index evaluation between construction and selection:\n%s", cpp)
	}
}

func TestCPPLocalAliasTemporaryProjectionRejections(t *testing.T) {
	for name, edit := range map[string]func(*Expression){
		"unknown member":  func(e *Expression) { e.Name = "unknown" },
		"unknown factory": func(e *Expression) { e.Arguments[0].Target = "missing" },
		"out of bounds":   func(e *Expression) { e.Arguments[1] = effectConstant(2) },
		"missing index":   func(e *Expression) { e.Arguments = e.Arguments[:1] },
		"extra index":     func(e *Expression) { e.Arguments = append(e.Arguments, effectConstant(0)) },
		"unknown index":   func(e *Expression) { e.Arguments[1] = ownedVar("outside", TypeU32) },
	} {
		t.Run(name, func(t *testing.T) {
			m := temporaryMemberModule("c-array-ref", true)
			edit(m.Functions[0].Body[1].Value)
			if _, _, err := Encode(m); err == nil {
				t.Fatal("invalid member projection passed KIR validation")
			}
			if cpp, err := EmitCPP(m); err == nil || len(cpp) != 0 {
				t.Fatalf("invalid member projection reached C++: %v", err)
			}
		})
	}
}
