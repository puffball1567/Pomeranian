package kir

import (
	"strings"
	"testing"
)

func cppScalarNewModule() Module {
	m := localAliasModule(cppScalarNew)
	body := m.Functions[0].Body
	m.Functions[0].Body = append(body[:3],
		ownedDeclare("total", ownedVar("alias", TypeU32)),
		Statement{Op: "cpp-delete", Name: "alias"},
		ownedReturn(ownedVar("total", TypeU32)))
	return m
}

func TestCPPScalarNewDelete(t *testing.T) {
	m := cppScalarNewModule()
	encoded, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	out, err := EmitCPP(got)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"@refcheck file", "@mem allocation_l1 { free: delete, owner: l1 }", "std::uint32_t* const l1 = new std::uint32_t(l0);", "(*l1) =", "delete l1;"} {
		if !strings.Contains(string(out), part) {
			t.Errorf("missing %s", part)
		}
	}
	if !got.NeedsSourceKoichiro() {
		t.Fatal("missing source gate")
	}
	if _, err := EmitFreestandingCPP(got); err == nil {
		t.Fatal("new on freestanding target")
	}
	if _, err := EmitGo(got, "sample"); err == nil {
		t.Fatal("new on value backend")
	}
}

func TestCPPScalarNewRejections(t *testing.T) {
	for name, edit := range map[string]func([]Statement){
		"borrowed":           func(b []Statement) { b[1].CPPAlias = "pointer" },
		"wrong owner":        func(b []Statement) { b[4].Name = "x" },
		"missing delete":     func(b []Statement) { b[4] = b[2] },
		"double delete":      func(b []Statement) { b[3] = b[4] },
		"read after delete":  func(b []Statement) { b[3], b[4] = b[4], b[3] },
		"write after delete": func(b []Statement) { b[3] = b[4]; b[4] = b[2]; b[5] = ownedReturn(ownedVar("x", TypeU32)) },
		"alias":              func(b []Statement) { b[3].CPPAlias = "lvalue" },
		"bad delete":         func(b []Statement) { b[4].Value = b[3].Value },
		"wrong type":         func(b []Statement) { b[1].Type = TypeU64 },
	} {
		t.Run(name, func(t *testing.T) {
			m := cppScalarNewModule()
			edit(m.Functions[0].Body)
			if out, err := EmitCPP(m); err == nil || len(out) > 0 {
				t.Fatal("invalid scalar lifetime accepted")
			}
		})
	}
}
