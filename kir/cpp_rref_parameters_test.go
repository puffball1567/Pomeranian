package kir

import (
	"strings"
	"testing"
)

func TestCPPRRefAliasTemporary(t *testing.T) {
	for _, mode := range []string{"lvalue", "const-lvalue", "rvalue", "const-rvalue", "pointer", "const-pointer"} {
		t.Run(mode, func(t *testing.T) {
			m := aliasParameterModule(mode)
			m.Functions[0].Body[1] = ownedReturn(ownedCall("read_slot", TypeU32, effectConstant(42)))
			code, err := EmitCPP(m)
			if mode == "lvalue" || mode == "pointer" || mode == "const-pointer" {
				if err == nil || len(code) != 0 {
					t.Fatal("accepted a temporary without a compatible reference")
				}
				return
			}
			if err != nil || !strings.Contains(string(code), "static_cast<std::uint32_t>(42") {
				t.Fatalf("missing typed temporary: %v\n%s", err, code)
			}
		})
	}
}

func TestCPPRRefAliasRejections(t *testing.T) {
	for name, edit := range map[string]func(*Function, *Function){
		"discard const": func(caller, _ *Function) {
			caller.Body[0].ReadOnly = true
		},
		"write to const rvalue": func(_, callee *Function) {
			callee.Parameters[0].CPPAlias = "const-rvalue"
			callee.Body = append([]Statement{ownedAssign("slot", effectConstant(4))}, callee.Body...)
		},
		"mismatched temporary": func(caller, _ *Function) {
			caller.Body[1] = ownedReturn(ownedCall("read_slot", TypeU32, Expression{Op: "constant", Type: TypeU64, Value: "1"}))
		},
		"temporary array projection": func(caller, _ *Function) {
			items := Expression{Op: "array-new", Type: ArrayType(1, TypeU32), Arguments: []Expression{effectConstant(3)}}
			element := Expression{Op: "array-index", Type: TypeU32, Arguments: []Expression{items, effectConstant(0)}}
			caller.Body[1] = ownedReturn(ownedCall("read_slot", TypeU32, element))
		},
	} {
		t.Run(name, func(t *testing.T) {
			m := aliasParameterModule("rvalue")
			edit(&m.Functions[0], &m.Functions[1])
			if code, err := EmitCPP(m); err == nil || len(code) != 0 {
				t.Fatal("invalid rvalue binding reached C++ emission")
			}
		})
	}
}
