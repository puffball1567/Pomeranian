package kir

import (
	"strings"
	"testing"
)

func TestNativeUnionActiveMember(t *testing.T) {
	u := Type(`native-union:[{"name":"time","type":"u64"},{"name":"code","type":"i16"}]`)
	local := Expression{Op: "variable", Type: u, Name: "value"}
	short := Expression{Op: "constant", Type: TypeI16, Value: "-1"}
	wide := Expression{Op: "constant", Type: TypeU64, Value: "42"}
	init := Expression{Op: "native-union-new", Type: u, Name: "code", Arguments: []Expression{short}}
	empty := Expression{Op: "native-union-value-init", Type: u}
	store := Expression{Op: "native-union-write", Type: TypeVoid, Name: "time", Arguments: []Expression{local, wide}}
	read := Expression{Op: "native-union-read", Type: TypeU64, Name: "time", Arguments: []Expression{local}}
	cond := Expression{Op: "constant", Type: TypeBool, Value: "true"}
	guard := Expression{Op: "binary", Type: TypeBool, Operator: "<", Arguments: []Expression{read, wide}}
	write := Statement{Op: "discard", Value: &store}
	change := Statement{Op: "discard", Value: &Expression{Op: "native-union-write", Type: TypeVoid, Name: "code", Arguments: []Expression{local, short}}}
	join := Statement{Op: "if", Condition: &cond, Then: []Statement{write}, Else: []Statement{write}}
	for _, tc := range []struct {
		name     string
		init     *Expression
		between  []Statement
		readOnly bool
		want     string
	}{
		{"store establishes member", &init, []Statement{write}, false, ""},
		{"break bypasses post", &init, []Statement{{Op: "for", Condition: &cond, Body: []Statement{write, {Op: "break"}}, Post: []Statement{change}}}, false, ""},
		{"continue runs post", &empty, []Statement{{Op: "for", Condition: &guard, Body: []Statement{change, {Op: "continue"}}, Post: []Statement{write}}}, false, ""},
		{"equal branch members", &init, []Statement{join}, false, ""},
		{"old active member", &init, nil, false, "not proven active"},
		{"default initialization has no active member", nil, nil, false, "not proven active"},
		{"first store starts lifetime", nil, []Statement{write}, false, ""},
		{"empty braces select declaration order", &empty, nil, true, ""},
		{"immutable local requires initializer", nil, nil, true, "requires an initializer"},
		{"different branch members", &init, []Statement{{Op: "if", Condition: &cond, Then: []Statement{write}}}, false, "not proven active"},
		{"immutable local", &init, []Statement{write}, true, "mutable local"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := []Statement{{Op: "declare", Name: local.Name, Type: u, Value: tc.init, ReadOnly: tc.readOnly}}
			body = append(body, tc.between...)
			body = append(body, Statement{Op: "return", Value: &read})
			m := Module{Version: Version, Name: "unions", Entry: "result", Functions: []Function{{
				Name: "result", Symbol: "result", ExportC: true, Result: TypeU64, Body: body,
			}}}
			err := Validate(m)
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("expected diagnostic %q, got %v", tc.want, err)
			}
		})
	}
}

func TestNativeUnionDefaultDeclarationEmitsType(t *testing.T) {
	u := Type(`native-union:[{"name":"value","type":"bool"}]`)
	m := Module{Version: Version, Name: "unions", Entry: "result", Functions: []Function{{
		Name: "result", Symbol: "result", ExportC: true, Result: TypeI64, Body: []Statement{
			{Op: "declare", Name: "unused", Type: u},
			{Op: "return", Value: &Expression{Op: "constant", Type: TypeI64, Value: "42"}},
		},
	}}}
	code, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	name := cppNativeUnionName(u)
	if !strings.Contains(string(code), "union "+name+" {\n  bool value;\n};") ||
		!strings.Contains(string(code), name+" l0;") {
		t.Fatal("C++ must declare the union type and preserve default initialization")
	}
}
