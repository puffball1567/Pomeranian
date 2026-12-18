package kir

import (
	"bytes"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/koichirochecks"
)

func localAliasModule(kind string) Module {
	m := scalarWhileModule()
	alias := ownedDeclare("alias", ownedVar("x", TypeU32))
	alias.CPPAlias = kind
	m.Functions[0].Body = []Statement{
		ownedDeclare("x", effectConstant(1)), alias,
		ownedAssign("alias", effectConstant(42)), ownedReturn(ownedVar("x", TypeU32)),
	}
	return m
}

func TestCPPLocalAliasTransport(t *testing.T) {
	for kind, spelling := range map[string]string{
		"lvalue":  "std::uint32_t& l1 = l0;",
		"rvalue":  "std::uint32_t&& l1 = static_cast<std::uint32_t&&>(l0);",
		"pointer": "std::uint32_t* const l1 = &l0;",
	} {
		m := localAliasModule(kind)
		before, _, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		got, err := Decode(before)
		if err != nil {
			t.Fatal(err)
		}
		after, _, err := Encode(got)
		if err != nil || !bytes.Equal(before, after) || got.Functions[0].Body[1].CPPAlias != kind {
			t.Fatalf("lost %s through KIR: %v", kind, err)
		}
		checks, err := got.SourceKoichiroChecks()
		if err != nil || !got.NeedsSourceKoichiro() || checks&koichirochecks.References == 0 {
			t.Fatal("missing reference gate", err)
		}
		cpp, err := EmitCPP(got)
		if err != nil || !strings.Contains(string(cpp), spelling) || !strings.Contains(string(cpp), "@refcheck file") {
			t.Fatalf("missing %s or reference checks: %v", spelling, err)
		}
		if _, err := EmitGo(got, "sample"); err == nil {
			t.Fatal("alias silently copied by a value-only backend")
		}
	}
}

func TestCPPLocalAliasRejections(t *testing.T) {
	for name, edit := range map[string]func([]Statement){
		"unknown kind":                 func(s []Statement) { s[1].CPPAlias = "address" },
		"missing storage":              func(s []Statement) { s[1].Value = nil },
		"temporary":                    func(s []Statement) { s[1].Value = ptrExpression(effectConstant(42)) },
		"unknown target":               func(s []Statement) { s[1].Value.Name = "missing" },
		"wrong width":                  func(s []Statement) { s[1].Type = TypeU64 },
		"const root":                   func(s []Statement) { s[0].ReadOnly = true },
		"const write":                  func(s []Statement) { s[1].ReadOnly = true },
		"alias metadata on assignment": func(s []Statement) { s[2].CPPAlias = "pointer" },
		"expired":                      func(s []Statement) { s[0] = Statement{Op: "block", Body: []Statement{s[0]}} },
	} {
		t.Run(name, func(t *testing.T) {
			m := localAliasModule("pointer")
			edit(m.Functions[0].Body)
			if code, err := EmitCPP(m); err == nil || len(code) != 0 {
				t.Fatal("unchecked alias emitted")
			}
		})
	}
}

func TestCPPLocalAliasEffects(t *testing.T) {
	for _, kind := range []string{"lvalue", "rvalue", "pointer"} {
		t.Run(kind, func(t *testing.T) {
			m := localAliasModule(kind)
			body := m.Functions[0].Body
			requireBlocked := func() {
				t.Helper()
				if out, err := EmitCPP(m); err == nil || !strings.Contains(err.Error(), "C++ local aliases") || len(out) != 0 {
					t.Fatalf("expected incompatible alias effects to block emission, got %v", err)
				}
			}
			body[3] = ownedReturn(Expression{Op: "atomic-load", Type: TypeU32, Operator: "acquire",
				Arguments: []Expression{ownedVar("x", TypeU32)}})
			requireBlocked()

			m.Functions = append(m.Functions, Function{
				Name: "Accept", Symbol: "accept", Result: TypeU32,
				Parameters: []Value{{Name: "input", Type: TypeU32}},
				Body:       []Statement{ownedReturn(ownedVar("input", TypeU32))},
			})
			body[3] = ownedReturn(ownedCall("accept", TypeU32, ownedVar("x", TypeU32)))
			if _, err := EmitCPP(m); err != nil {
				t.Fatalf("ordinary value call failed: %v", err)
			}
			m.Functions[1].ParameterMinimums = map[string]string{"input": "1"}
			requireBlocked()
		})
	}
}
