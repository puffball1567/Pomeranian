package kir

import (
	"strings"
	"testing"
)

// Build KIR directly to check the backend independently of source diagnostics.
func structAliasModule(mode string) Module {
	cell := Type(`native-struct:Cell:[{"name":"count","type":"u32"}]`)
	m := scalarWhileModule()
	value := Expression{Op: "native-struct-new", Type: cell}
	field := Expression{Op: "native-struct-read", Type: TypeU32, Name: "count", Arguments: []Expression{ownedVar("item", cell)}}
	m.Functions[0].Body = []Statement{
		ownedDeclare("root", value),
		ownedReturn(ownedCall("inspect", TypeU32, ownedVar("root", cell))),
	}
	m.Functions = append(m.Functions, Function{
		Name: "Inspect", Symbol: "inspect", Result: TypeU32,
		Parameters: []Value{{Name: "item", Type: cell, CPPAlias: mode}},
		Body:       []Statement{ownedReturn(field)},
	})
	return m
}

func TestCPPStructAliasTransport(t *testing.T) {
	for mode, suffix := range map[string]string{
		"lvalue": "&", "const-lvalue": "&", "pointer": "* const", "const-pointer": "* const",
	} {
		t.Run(mode, func(t *testing.T) {
			m := structAliasModule(mode)
			p := m.Functions[1].Parameters[0]
			typ := cppNativeStructName(p.Type)
			if strings.HasPrefix(mode, "const-") {
				typ = "const " + typ
				m.Functions[0].Body[0].ReadOnly = true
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
			if err != nil || !strings.Contains(string(cpp), "inspect("+typ+suffix+" p0") || !strings.Contains(string(cpp), "@refcheck file") {
				t.Fatalf("expected a checked native %s parameter: %v\n%s", mode, err, cpp)
			}
		})
	}
}

func TestCPPStructAliasMutability(t *testing.T) {
	for _, mode := range []string{"lvalue", "const-lvalue", "pointer", "const-pointer"} {
		for _, via := range []string{"member", "forward", "local", "field"} {
			t.Run(mode+"/"+via, func(t *testing.T) {
				m := structAliasModule(mode)
				f := &m.Functions[1]
				field := *f.Body[0].Value
				root := field.Arguments[0]
				var edit Statement
				switch via {
				case "member":
					write := Expression{Op: "native-struct-write", Type: TypeVoid, Name: "count", Arguments: []Expression{root, effectConstant(9)}}
					edit = Statement{Op: "discard", Value: &write}
				case "field":
					edit = ownedDeclare("alias", field)
					edit.CPPAlias = "pointer"
				case "local":
					edit = ownedDeclare("alias", root)
					edit.CPPAlias = "lvalue"
				case "forward":
					edit = ownedDeclare("snapshot", ownedCall("change", TypeU32, field))
				}
				f.Body = append([]Statement{edit}, f.Body...)
				if via == "forward" {
					m.Functions = append(m.Functions, Function{Name: "Change", Symbol: "change", Result: TypeU32,
						Parameters: []Value{{Name: "target", Type: TypeU32, CPPAlias: "lvalue"}},
						Body:       []Statement{ownedAssign("target", effectConstant(9)), ownedReturn(ownedVar("target", TypeU32))}})
				}
				cpp, err := EmitCPP(m)
				if strings.HasPrefix(mode, "const-") {
					if err == nil || len(cpp) != 0 {
						t.Fatal("mutable access through a const struct")
					}
				} else if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestCPPStructAliasTemporary(t *testing.T) {
	m := aliasParameterModule("const-lvalue")
	value := *structAliasModule("pointer").Functions[0].Body[0].Value
	field := Expression{Op: "native-struct-read", Name: "count", Type: TypeU32, Arguments: []Expression{value}}
	m.Functions[0].Body[1] = ownedReturn(ownedCall("read_slot", TypeU32, field))
	cpp, err := EmitCPP(m)
	if err != nil || !strings.Contains(string(cpp), "auto& kir_slot0 = (kir_lifetime_kir_slot0).count;") {
		t.Fatalf("expected a retained struct for the read-only argument, got %v", err)
	}
	m.Functions[1].Parameters[0].CPPAlias = "lvalue"
	if cpp, err := EmitCPP(m); err == nil || len(cpp) != 0 || !strings.Contains(err.Error(), "requires exact storage") {
		t.Fatalf("expected a storage diagnostic, got %v", err)
	}
}

func TestCPPStructAliasValueResult(t *testing.T) {
	for _, mode := range []string{"const-lvalue", "const-pointer"} {
		t.Run(mode, func(t *testing.T) {
			m := structAliasModule(mode)
			cell := m.Functions[1].Parameters[0].Type
			m.Functions[1].Result = cell
			m.Functions[1].Body = []Statement{ownedReturn(ownedVar("item", cell))}
			initial := Expression{Op: "native-struct-new", Type: cell, Fields: []string{"count"}, Arguments: []Expression{effectConstant(42)}}
			m.Functions[0].Body = []Statement{
				ownedDeclare("original", initial),
				ownedDeclare("copy", ownedCall("inspect", cell, ownedVar("original", cell))),
				ownedAssign("original", Expression{Op: "native-struct-new", Type: cell}),
				ownedReturn(Expression{Op: "native-struct-read", Type: TypeU32, Name: "count", Arguments: []Expression{ownedVar("copy", cell)}}),
			}
			cpp, err := EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			cpp = append(cpp, []byte("\nint main() { return kir_result() == 42 ? 0 : 1; }\n")...)
			for _, compiler := range []string{"clang++", "g++"} {
				binary := foreignCompile(t, compiler, cpp, "-O2", "-fsanitize=undefined", "-fno-sanitize-recover=all")
				if _, diagnostic, err := foreignRun(t, binary, ""); err != nil {
					t.Fatalf("%s failed to retain the struct snapshot: %v %s", compiler, err, diagnostic)
				}
			}
		})
	}
}
