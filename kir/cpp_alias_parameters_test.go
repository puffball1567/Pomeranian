package kir

import (
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/koichirochecks"
)

func aliasParameterModule(mode string) Module {
	m := scalarWhileModule()
	m.Functions[0].Body = []Statement{
		ownedDeclare("x", effectConstant(1)),
		ownedReturn(ownedCall("read_slot", TypeU32, ownedVar("x", TypeU32))),
	}
	m.Functions = append(m.Functions, Function{
		Name: "ReadSlot", Symbol: "read_slot", Result: TypeU32,
		Parameters: []Value{{Name: "slot", Type: TypeU32, CPPAlias: mode}},
		Body:       []Statement{ownedReturn(ownedVar("slot", TypeU32))},
	})
	return m
}

func TestCPPAliasParameterTransport(t *testing.T) {
	for mode, suffix := range map[string]string{
		"lvalue": "std::uint32_t& p0", "const-lvalue": "const std::uint32_t& p0",
		"rvalue": "std::uint32_t&& p0", "const-rvalue": "const std::uint32_t&& p0",
		"pointer": "std::uint32_t* const p0", "const-pointer": "const std::uint32_t* const p0",
	} {
		t.Run(mode, func(t *testing.T) {
			m := aliasParameterModule(mode)
			m.Functions[0].Body[0].ReadOnly = strings.HasPrefix(mode, "const-")
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if got.Functions[1].Parameters[0].CPPAlias != mode {
				t.Fatal("lost passing mode")
			}
			checks, err := got.SourceKoichiroChecks()
			if err != nil || !got.NeedsSourceKoichiro() || checks&koichirochecks.References == 0 {
				t.Fatal("missing reference gate", err)
			}
			cpp, err := EmitCPP(got)
			if err != nil || !strings.Contains(string(cpp), suffix) || !strings.Contains(string(cpp), "@refcheck file") {
				t.Fatalf("missing %s or reference checks: %v\n%s", suffix, err, cpp)
			}
			if _, err := EmitGo(got, "sample"); err == nil {
				t.Fatal("value backend accepted native storage")
			}
		})
	}
}

func TestCPPAliasParameterRejections(t *testing.T) {
	for name, edit := range map[string]func(*Function, *Function){
		"unknown mode": func(_, f *Function) { f.Parameters[0].CPPAlias = "address" },
		"const target": func(caller, _ *Function) { caller.Body[0].ReadOnly = true },
		"literal": func(caller, _ *Function) {
			caller.Body[1] = ownedReturn(ownedCall("read_slot", TypeU32, effectConstant(3)))
		},
		"const write": func(_, f *Function) {
			f.Parameters[0].CPPAlias = "const-pointer"
			f.Body = append([]Statement{ownedAssign("slot", effectConstant(8))}, f.Body...)
		},
		"export":   func(_, f *Function) { f.ExportC = true },
		"throwing": func(_, f *Function) { f.Throws = true },
	} {
		t.Run(name, func(t *testing.T) {
			m := aliasParameterModule("pointer")
			edit(&m.Functions[0], &m.Functions[1])
			if code, err := EmitCPP(m); err == nil || len(code) != 0 {
				t.Fatal("unchecked alias emitted")
			}
		})
	}
}

// The first argument is read before the second updates it. Check both a
// regular value call and a nested call with two aliases of the same object.
func TestCPPAliasParameterEvaluation(t *testing.T) {
	m := aliasParameterModule("pointer")
	x, slot := ownedVar("x", TypeU32), ownedVar("slot", TypeU32)
	add := func(a, b Expression) Expression {
		return Expression{Op: "binary", Type: TypeU32, Operator: "+", Arguments: []Expression{a, b}}
	}
	m.Functions[1].Body = []Statement{ownedAssign("slot", add(slot, effectConstant(1))), ownedReturn(slot)}
	m.Functions = append(m.Functions,
		Function{Name: "Sum", Symbol: "sum", Result: TypeU32, Parameters: []Value{{Name: "a", Type: TypeU32}, {Name: "b", Type: TypeU32}},
			Body: []Statement{ownedReturn(add(ownedVar("a", TypeU32), ownedVar("b", TypeU32)))}},
		Function{Name: "Accumulate", Symbol: "accumulate", Result: TypeU32,
			Parameters: []Value{{Name: "slot", Type: TypeU32, CPPAlias: "lvalue"}, {Name: "delta", Type: TypeU32}, {Name: "view", Type: TypeU32, CPPAlias: "const-pointer"}},
			Body:       []Statement{ownedAssign("slot", add(slot, ownedVar("delta", TypeU32))), ownedReturn(ownedVar("view", TypeU32))}})
	bump := ownedCall("read_slot", TypeU32, x)
	m.Functions[0].Body = []Statement{
		ownedDeclare("x", effectConstant(1)),
		ownedDeclare("a", ownedCall("sum", TypeU32, x, bump)),
		ownedDeclare("b", ownedCall("accumulate", TypeU32, x, bump, x)),
		ownedReturn(add(ownedVar("a", TypeU32), add(ownedVar("b", TypeU32), x))),
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	// a = 1 + 2, b = 3 + 3, x = 6.
	cpp = append(cpp, []byte("\n#include <cstdio>\nint main() { std::printf(\"%u\\n\", static_cast<unsigned>(kir_result())); }\n")...)
	runForeignNativeMatrix(t, cpp, "", []byte("15\n"))
}
