package kir

import (
	"strings"
	"testing"
)

func TestCPPUnsignedForStep(t *testing.T) {
	for _, typ := range []Type{TypeU8, TypeU16, TypeU32, TypeU64, TypeI8, TypeI16, TypeI32, TypeI64} {
		for _, op := range []string{"+", "-"} {
			t.Run(string(typ)+op, func(t *testing.T) {
				one := Expression{Op: "constant", Type: typ, Value: "1"}
				counter := ownedVar("n", typ)
				step := ownedAssign("n", Expression{Op: "binary", Type: typ, Operator: op, Arguments: []Expression{counter, one}})
				want := ""
				if typ == TypeU8 || typ == TypeU16 || typ == TypeU32 || typ == TypeU64 {
					want = op + op + "(*p)"
				}
				if got := cppUnsignedForStep(step, "(*p)", "(*p)"); got != want {
					t.Fatalf("got %q, want %q", got, want)
				}
				if cppUnsignedForStep(step, "n", "checked(n)") != "" {
					t.Fatal("discarded a checked read")
				}
			})
		}
	}
}

func TestCPPUnsignedForStepEmission(t *testing.T) {
	for name, tc := range map[string]struct {
		edit func(*Expression)
		want string
	}{
		"converted one": {func(e *Expression) {
			e.Arguments[1] = Expression{Op: "convert", Type: TypeU32, Target: string(TypeU32),
				Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "1"}}}
		}, "++l0"},
		"other step":     {func(e *Expression) { e.Arguments[1].Value = "2" }, " + "},
		"other operator": {func(e *Expression) { e.Operator = "^" }, " ^ "},
		"other operand":  {func(e *Expression) { e.Arguments[0] = effectConstant(0) }, " + "},
	} {
		t.Run(name, func(t *testing.T) {
			m := countedForModule()
			tc.edit(m.Functions[0].Body[1].Post[0].Value)
			code, err := EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			_, header, _ := strings.Cut(string(code), "for (; ")
			header, _, _ = strings.Cut(header, ") {")
			if !strings.Contains(header, tc.want) {
				t.Fatalf("expected %q in loop header %q", tc.want, header)
			}
		})
	}
}
