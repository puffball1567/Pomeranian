package kir

import (
	"strings"
	"testing"
)

func TestCPPNestedScalarSubscripts(t *testing.T) {
	matrix := ArrayType(2, ArrayType(3, TypeU32))
	root := ownedVar("grid", matrix)
	i, j := ownedVar("i", TypeU32), ownedVar("j", TypeU32)
	row, col := effectConstant(1), effectConstant(2)
	locals := map[string]string{"grid": "a", "i": "r", "j": "c"}
	for _, tc := range []struct {
		name          string
		first, second Expression
		read, write   string
	}{
		{"literals", row, col, "((a)[1LL])[2LL]", "((a)[1LL])[2LL]"},
		{"row", i, col, "(kir_array_at(a, r))[2LL]", "(kir_array_at(a, kir_index0))[2LL]"},
		{"column", row, j, "kir_array_at((a)[1LL], c)", "kir_array_at((a)[1LL], kir_index1)"},
		{"both", i, j, "kir_array_at(kir_array_at(a, r), c)", "kir_array_at(kir_array_at(a, kir_index0), kir_index1)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := []Expression{tc.first, tc.second}
			read, err := emitCPPExpression(nestedArrayRead(root, path...), locals, nil)
			if err != nil || read != "static_cast<std::uint32_t>("+tc.read+")" {
				t.Fatalf("unexpected read %s: %v", read, err)
			}
			s := Statement{Op: "array-update", Name: "grid", Type: matrix, Indices: path}
			staged, target, err := emitCPPArrayAddress(s, locals, nil, nil, "")
			if err != nil || target != tc.write || strings.Count(staged, "auto kir_index") != strings.Count(tc.read, "kir_array_at") {
				t.Fatalf("unexpected address %s %s: %v", staged, target, err)
			}
		})
	}
}

func TestCPPNestedScalarOrder(t *testing.T) {
	matrix := ArrayType(2, ArrayType(3, TypeU32))
	functions := map[string]Function{
		"make":   {Symbol: "make_grid", Result: matrix},
		"row":    {Symbol: "get_row", Result: TypeU32},
		"column": {Symbol: "get_column", Result: TypeU32},
	}
	for _, e := range []Expression{
		nestedArrayRead(ownedCall("make", matrix), effectConstant(0), effectConstant(1)),
		nestedArrayRead(ownedVar("a", matrix), ownedCall("row", TypeU32), ownedCall("column", TypeU32)),
	} {
		read, err := emitCPPExpression(e, map[string]string{"a": "grid"}, functions)
		if err != nil || !strings.Contains(read, "auto&& kir_array =") {
			t.Fatalf("missing lifetime or ordering scope: %v %s", err, read)
		}
		if e.Arguments[1].Op == "call" {
			if strings.Count(read, "get_row()") != 1 || strings.Count(read, "get_column()") != 1 || strings.Index(read, "get_row()") > strings.Index(read, "get_column()") {
				t.Fatal(read)
			}
		} else if strings.Count(read, "make_grid()") != 1 {
			t.Fatal(read)
		}
	}
}
