package kir

import (
	"strings"
	"testing"
)

func TestCPPScopedForInitializer(t *testing.T) {
	for _, scoped := range []bool{false, true} {
		m := countedForModule()
		f := &m.Functions[0]
		if scoped {
			f.Body = []Statement{
				{Op: "block", Body: f.Body[:2]},
				ownedReturn(effectConstant(7)),
			}
		}
		out, err := EmitCPP(m)
		if err != nil {
			t.Fatal(err)
		}
		code := string(out)
		if strings.Contains(code, "for ([[maybe_unused]] std::uint32_t l0 = ") != scoped ||
			strings.Count(code, "std::uint32_t l0 = ") != 1 {
			t.Fatalf("incorrect counter scope (scoped=%v):\n%s", scoped, code)
		}
	}
}

func TestCPPForInitializerKeepsSeparateStorage(t *testing.T) {
	loop := countedForModule().Functions[0].Body[1]
	for name, change := range map[string]func(*Statement){
		"alias":         func(s *Statement) { s.CPPAlias = "lvalue" },
		"allocation":    func(s *Statement) { s.CPPAlias = cppScalarNew },
		"uninitialized": func(s *Statement) { s.Value = nil },
		"aggregate":     func(s *Statement) { s.Type = TypeString },
	} {
		t.Run(name, func(t *testing.T) {
			init := ownedDeclare("x", effectConstant(1))
			change(&init)
			if cppScopedForInitializer([]Statement{init, loop}) {
				t.Fatal("special storage moved into loop header")
			}
		})
	}
}
