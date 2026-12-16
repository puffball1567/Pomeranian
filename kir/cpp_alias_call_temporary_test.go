package kir

import (
	"bytes"
	"strings"
	"testing"
)

func temporaryAliasCall(mode string, row bool) Module {
	m := cArrayAliasModule(mode)
	arg := &m.Functions[0].Body[1].Value.Arguments[0]
	frame := arg.Arguments[0].Type
	m.Functions = append(m.Functions, Function{
		Name: "Make", Symbol: "make_frame", Result: frame,
		Body: []Statement{ownedReturn(Expression{Op: "native-struct-new", Type: frame})},
	})
	arg.Arguments[0] = ownedCall("make_frame", frame)
	if !row {
		arg.Op, arg.Type = "native-struct-array-read", TypeU32
		arg.Arguments = append(arg.Arguments, effectConstant(0))
		m.Functions[1] = aliasParameterModule(mode).Functions[1]
	}
	return m
}

func TestCPPAliasCallTemporaryModes(t *testing.T) {
	for _, tc := range []struct {
		mode       string
		row, valid bool
	}{
		{"const-lvalue", false, true}, {"rvalue", false, true}, {"const-rvalue", false, true},
		{"lvalue", false, false}, {"pointer", false, false}, {"const-pointer", false, false},
		{"const-c-array-ref", true, true}, {"c-array-rvalue", true, true}, {"const-c-array-rvalue", true, true},
		{"c-array-ref", true, false}, {"c-array-pointer", true, false}, {"const-c-array-pointer", true, false},
		{"const-lvalue", true, false}, {"rvalue", true, false},
	} {
		name := tc.mode + "-element"
		if tc.row {
			name = tc.mode + "-row"
		}
		t.Run(name, func(t *testing.T) {
			m := temporaryAliasCall(tc.mode, tc.row)
			if !tc.valid {
				if _, _, err := Encode(m); err == nil {
					t.Fatal("invalid argument passed KIR validation")
				}
				if cpp, err := EmitCPP(m); err == nil || len(cpp) != 0 {
					t.Fatal("invalid binding reached native output")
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
			if err != nil {
				t.Fatal(err)
			}
			code := string(cpp)
			qualifier := "auto "
			if strings.HasPrefix(tc.mode, "const-") {
				qualifier = "const auto "
			}
			if !strings.Contains(code, qualifier+"kir_lifetime_kir_slot0 = make_frame();") ||
				!strings.Contains(code, "auto& kir_slot0 = (kir_lifetime_kir_slot0).data[1]") ||
				!strings.Contains(code, "@refcheck file") || strings.Count(code, "= make_frame();") != 1 {
				t.Fatalf("missing lifetime or reference checking for %s", tc.mode)
			}
			after, _, err := Encode(got)
			if err != nil || !bytes.Equal(data, after) {
				t.Fatal("emission mutated the input KIR")
			}
		})
	}
}

func TestCPPAliasCallTemporaryOrder(t *testing.T) {
	m := temporaryAliasCall("c-array-rvalue", true)
	call := m.Functions[0].Body[1].Value
	m.Functions = append(m.Functions, Function{Name: "Next", Symbol: "next", Result: TypeU32, Body: []Statement{ownedReturn(effectConstant(0))}})
	call.Arguments[0].Arguments[1] = ownedCall("next", TypeU32)
	second := call.Arguments[0]
	second.Arguments = []Expression{ownedCall("make_frame", second.Arguments[0].Type), effectConstant(1)}
	call.Arguments = append(call.Arguments, second, ownedCall("next", TypeU32))
	m.Functions[1].Parameters = append(m.Functions[1].Parameters,
		Value{Name: "other", Type: second.Type, CPPAlias: "const-c-array-ref"}, Value{Name: "last", Type: TypeU32})
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	rest := string(cpp)
	for _, want := range []string{
		"kir_lifetime_kir_slot0 = make_frame();",
		"auto& kir_slot0 =", "(next())", "kir_native_field_at_3_data(",
		"kir_lifetime_kir_slot1 = make_frame();",
		"auto& kir_slot1 =", "kir_operand2 = next();",
		"return read_slot(static_cast<std::type_identity_t<std::uint32_t[2]>&&>(kir_slot0), kir_slot1, kir_operand2)",
	} {
		var found bool
		_, rest, found = strings.Cut(rest, want)
		if !found {
			t.Fatalf("missing or out-of-order %q", want)
		}
	}
}

func TestCPPAliasCallTemporaryInvalidPath(t *testing.T) {
	for name, edit := range map[string]func(*Expression){
		"out of bounds":   func(arg *Expression) { arg.Arguments[1] = effectConstant(3) },
		"wrong rank":      func(arg *Expression) { arg.Arguments = arg.Arguments[:1] },
		"unknown factory": func(arg *Expression) { arg.Arguments[0].Target = "missing" },
		"unbound index":   func(arg *Expression) { arg.Arguments[1] = ownedVar("outside", TypeU32) },
		"wrong field":     func(arg *Expression) { arg.Name = "unknown" },
	} {
		t.Run(name, func(t *testing.T) {
			m := temporaryAliasCall("const-c-array-ref", true)
			edit(&m.Functions[0].Body[1].Value.Arguments[0])
			if cpp, err := EmitCPP(m); err == nil || len(cpp) != 0 {
				t.Fatal("invalid projection reached native output")
			}
		})
	}
}
