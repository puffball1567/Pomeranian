package kir

import (
	"strings"
	"testing"
)

func TestCPPArrayAliasStorage(t *testing.T) {
	for _, tc := range []struct {
		name, mode       string
		readOnly         bool
		index            Expression
		temporary, valid bool
	}{
		{"writable", "lvalue", false, effectConstant(1), false, true},
		{"read only", "const-pointer", true, effectConstant(1), false, true},
		{"discard const", "pointer", true, effectConstant(1), false, false},
		{"past end", "lvalue", false, effectConstant(2), false, false},
		{"variable index", "const-lvalue", false, ownedVar("i", TypeU32), false, true},
		{"temporary root", "const-pointer", false, effectConstant(1), true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := aliasParameterModule(tc.mode)
			typ := ArrayType(2, TypeU32)
			arr := Expression{Op: "array-new", Type: typ, Arguments: []Expression{effectConstant(7), effectConstant(8)}}
			root := ownedVar("items", typ)
			if tc.temporary {
				root = arr
			}
			slot := Expression{Op: "array-index", Type: TypeU32, Arguments: []Expression{root, tc.index}}
			m.Functions[0].Body = []Statement{
				ownedDeclare("items", arr), ownedDeclare("i", effectConstant(1)),
				ownedReturn(ownedCall("read_slot", TypeU32, slot)),
			}
			m.Functions[0].Body[0].ReadOnly = tc.readOnly
			cpp, err := EmitCPP(m)
			if !tc.valid {
				if err == nil || len(cpp) != 0 {
					t.Fatal("invalid slot reached C++ emission")
				}
				return
			}
			want := "(l0)[1]"
			if tc.index.Op == "variable" {
				want = "kir_array_at(kir_receiver, kir_index0)"
			}
			if err != nil || !strings.Contains(string(cpp), want) {
				t.Fatalf("expected a direct slot binding: %v\n%s", err, cpp)
			}
		})
	}
}

func TestCPPArrayAliasLocal(t *testing.T) {
	rowType := ArrayType(2, TypeU32)
	gridType := ArrayType(1, rowType)
	row := Expression{Op: "array-new", Type: rowType, Arguments: []Expression{effectConstant(1), effectConstant(2)}}
	grid := Expression{Op: "array-new", Type: gridType, Arguments: []Expression{row}}
	for _, mode := range []string{"pointer", "lvalue", "rvalue"} {
		t.Run(mode, func(t *testing.T) {
			m := scalarWhileModule()
			outer := Expression{Op: "array-index", Type: rowType, Arguments: []Expression{ownedVar("grid", gridType), effectConstant(0)}}
			inner := Expression{Op: "array-index", Type: TypeU32, Arguments: []Expression{outer, effectConstant(1)}}
			local := ownedDeclare("slot", inner)
			local.CPPAlias = mode
			m.Functions[0].Body = []Statement{ownedDeclare("grid", grid), local, ownedReturn(ownedVar("slot", TypeU32))}
			cpp, err := EmitCPP(m)
			if err != nil || !strings.Contains(string(cpp), "(l0)[0][1]") {
				t.Fatalf("expected direct nested binding: %v\n%s", err, cpp)
			}
			m.Functions[0].Body[0].ReadOnly = true
			if out, err := EmitCPP(m); err == nil || len(out) != 0 {
				t.Fatal("mutable alias bound to a constant grid")
			}
			m.Functions[0].Body[1].ReadOnly = true
			if _, err := EmitCPP(m); err != nil {
				t.Fatalf("read-only binding: %v", err)
			}
			outer.Arguments[1] = effectConstant(1)
			if out, err := EmitCPP(m); err == nil || len(out) != 0 {
				t.Fatal("invalid outer index reached C++ emission")
			}
		})
	}
}
