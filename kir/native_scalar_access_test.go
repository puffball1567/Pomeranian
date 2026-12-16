package kir

import (
	"strings"
	"testing"
)

func TestCPPScalarArraySubscripts(t *testing.T) {
	arr := ArrayType(2, TypeU32)
	init := Expression{Op: "array-new", Type: arr, Arguments: []Expression{effectConstant(7), effectConstant(8)}}
	for _, tc := range []struct {
		name  string
		index Expression
		want  string
	}{
		{"first", effectConstant(0), "(l0)[0LL]"},
		{"last", effectConstant(1), "(l0)[1LL]"},
		{"computed", ownedVar("i", TypeU32), "kir_array_at("},
		{"past end", effectConstant(2), ""},
		{"negative", Expression{Op: "constant", Type: TypeI64, Value: "-1"}, ""},
	} {
		for _, op := range []string{"read", "array-set", "array-update"} {
			t.Run(tc.name+"/"+op, func(t *testing.T) {
				m := scalarWhileModule()
				body := []Statement{ownedDeclare("a", init), ownedDeclare("i", effectConstant(1))}
				value := effectConstant(3)
				if op == "read" {
					value = Expression{Op: "array-index", Type: TypeU32, Arguments: []Expression{ownedVar("a", arr), tc.index}}
				} else {
					s := Statement{Op: op, Name: "a", Type: arr, Index: &tc.index, Value: &value}
					if op == "array-update" {
						s.Operator = "+"
					}
					body = append(body, s)
				}
				m.Functions[0].Body = append(body, ownedReturn(value))
				cpp, err := EmitCPP(m)
				if tc.want == "" {
					if err == nil || !strings.Contains(err.Error(), "out of bounds") || len(cpp) != 0 {
						t.Fatalf("invalid index reached emission: %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				_, bodyCPP, ok := strings.Cut(string(cpp), " l0 = ")
				if !ok || !strings.Contains(bodyCPP, tc.want) {
					t.Fatalf("expected %q in function body: %s", tc.want, bodyCPP)
				}
				if op == "read" && tc.index.Op == "variable" &&
					!strings.Contains(bodyCPP, "static_cast<std::uint32_t>(kir_array_at(l0, l1))") {
					t.Fatalf("expected one checked scalar read: %s", bodyCPP)
				}
				if tc.index.Op == "constant" {
					if strings.Contains(bodyCPP, "kir_array_at(") {
						t.Fatal("checked access retained for validated literal")
					}
					if op == "read" && !strings.Contains(bodyCPP, "static_cast<std::uint32_t>("+tc.want+")") {
						t.Fatal("literal read must produce a scalar value")
					}
				}
			})
		}
	}
}

func TestNativeStructScalarUpdateStaging(t *testing.T) {
	cell := Type(`native-struct:Cell:[{"name":"count","type":"u32"}]`)
	root := ownedVar("cell", cell)
	field := Expression{Op: "native-struct-read", Name: "count", Type: TypeU32, Arguments: []Expression{root}}
	functions := map[string]Function{
		"next": {Symbol: "next", Result: TypeU32},
		"make": {Symbol: "make_cell", Result: cell},
	}
	for _, tc := range []struct {
		name   string
		rhs    Expression
		want   string
		staged bool
	}{
		{"constant", effectConstant(1), "1LL", false},
		{"same member", field, "(local).count", false},
		{"call", ownedCall("next", TypeU32), "next()", true},
		{"temporary member", Expression{Op: "native-struct-read", Name: "count", Type: TypeU32, Arguments: []Expression{ownedCall("make", cell)}}, "(make_cell()).count", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			write := Expression{Op: "native-struct-write", Name: "count", Type: TypeVoid, Operator: "+", Arguments: []Expression{root, tc.rhs}}
			code, err := emitCPPExpression(write, map[string]string{"cell": "local"}, functions)
			if err != nil {
				t.Fatal(err)
			}
			if !tc.staged {
				if code != "(local).count = "+cppWrappingBinary(TypeU32, "+", "(local).count", tc.want) {
					t.Fatal(code)
				}
				return
			}
			if strings.Count(code, tc.want) != 1 || !strings.Contains(code, "kir_rhs = "+tc.want+"; auto&& kir_receiver = local;") ||
				!strings.Contains(code, cppWrappingBinary(TypeU32, "+", "kir_current", "kir_rhs")) {
				t.Fatal(code)
			}
		})
	}
}
