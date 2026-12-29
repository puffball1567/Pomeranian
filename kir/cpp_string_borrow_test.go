package kir

import (
	"strings"
	"testing"
)

func TestCPPStringBorrowBoundaries(t *testing.T) {
	text := ownedVar("text", TypeString)
	ref := Expression{Op: "function-ref", Target: "grow", Type: FunctionType([]Type{TypeString}, TypeString)}
	call := Expression{Op: "indirect-call", Type: TypeString, Arguments: []Expression{ref, text}}
	direct := Expression{Op: "call", Target: "grow", Type: TypeString, Arguments: []Expression{text}}
	for _, tc := range []struct {
		name   string
		change func(*Module)
		want   OwnershipMode
	}{
		{"immediate", func(*Module) {}, OwnershipBorrow},
		{"direct", func(m *Module) { m.Functions[1].Body[0] = ownedReturn(direct) }, OwnershipBorrow},
		{"entry", func(m *Module) { m.Entry = "grow" }, OwnershipValue},
		{"export", func(m *Module) { m.Exports = []Export{{Symbol: "grow"}} }, OwnershipValue},
		{"checked contract", func(m *Module) { m.Functions[0].SourceKoichiro = true }, OwnershipValue},
		{"escaped", func(m *Module) {
			m.Functions = append(m.Functions, Function{Symbol: "callback", Body: []Statement{ownedReturn(ref)}})
		}, OwnershipValue},
		{"explicit snapshots", func(m *Module) {
			m.Functions[1].Body[0].Value.SnapshotArguments = true
		}, OwnershipValue},
		{"effectful argument", func(m *Module) {
			e := direct
			e.Arguments = []Expression{text, {Op: "call", Target: "mutate", Type: TypeI64}}
			m.Functions[1].Body[0] = ownedReturn(e)
		}, OwnershipValue},
		{"nested assignment", func(m *Module) {
			m.Functions[0].Body = []Statement{{Op: "if", Then: []Statement{{Op: "assign", Name: "text", Value: &text}}}}
		}, OwnershipValue},
		{"recursive", func(m *Module) { m.Functions[0].Body[0] = ownedReturn(direct) }, OwnershipValue},
		{"unknown call", func(m *Module) {
			m.Functions[0].Body[0] = ownedReturn(Expression{Op: "call", Target: "foreign", Type: TypeString})
		}, OwnershipValue},
	} {
		t.Run(tc.name, func(t *testing.T) {
			helper := func(symbol string, ret Expression) Function {
				return Function{Symbol: symbol, Parameters: []Value{{Name: "text", Type: TypeString, Ownership: OwnershipValue}}, Result: TypeString, Body: []Statement{ownedReturn(ret)}}
			}
			m := Module{Functions: []Function{
				helper("grow", Expression{Op: "string-concat", Type: TypeString, Arguments: []Expression{text, text}}),
				helper("wrapper", call),
			}}
			tc.change(&m)
			got := cppBorrowReadOnlyStrings(m)
			if got.Functions[0].Parameters[0].Ownership != tc.want || m.Functions[0].Parameters[0].Ownership != OwnershipValue {
				t.Fatal("unexpected borrowing or mutated original KIR")
			}
			if tc.name == "immediate" {
				if got.Functions[1].Parameters[0].Ownership != OwnershipBorrow {
					t.Fatal("wrapper still copies")
				}
				code, err := emitCPPExpression(call, map[string]string{"text": "p0"}, functionMap(got))
				if err != nil || code != "grow(p0)" {
					t.Fatal(code, err)
				}
			}
			if tc.name == "unknown call" && got.Functions[1].Parameters[0].Ownership != OwnershipValue {
				t.Fatal("unknown effect was lost across a call")
			}
		})
	}
}

func TestCPPStringConcatFusion(t *testing.T) {
	text := ownedVar("s", TypeString)
	join := func(a, b Expression) Expression {
		return Expression{Op: "string-concat", Type: TypeString, Arguments: []Expression{a, b}}
	}
	first := join(text, Expression{Op: "string-literal", Type: TypeString, Value: "0061"})
	last := join(Expression{Op: "call", Target: "next", Type: TypeString}, text)
	expr := join(first, last)
	code, err := emitCPPExpression(expr, map[string]string{"s": "p0"}, map[string]Function{"next": {Symbol: "next", Result: TypeString}})
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"const auto kir_text_0 = p0;", "const auto& kir_text_2 = next();", "const auto& kir_text_3 = p0;", `kir_joined.append("\x00\x61", 2);`} {
		if !strings.Contains(code, part) {
			t.Fatalf("missing %s in %s", part, code)
		}
	}
	if strings.Count(code, ".reserve(") != 1 || strings.Count(code, ".append(") != 4 || strings.Count(code, "next()") != 1 || expr.Arguments[0].Op != "string-concat" {
		t.Fatal(code)
	}
}
