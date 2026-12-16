package kir

import (
	"strings"
	"testing"
)

var integerAlignmentOps = []string{"integer-bit-ceil-checked", "integer-align-up", "integer-align-down", "integer-is-aligned"}

func TestIntegerAlignmentContracts(t *testing.T) {
	for _, typ := range []Type{TypeU8, TypeU16, TypeU32, TypeU64} {
		for _, op := range integerAlignmentOps {
			e := Expression{Op: op, Type: integerSafeResultType(typ), Arguments: []Expression{{Op: "variable", Name: "a", Type: typ}}}
			if op != "integer-bit-ceil-checked" {
				e.Arguments = append(e.Arguments, Expression{Op: "variable", Name: "b", Type: typ})
			}
			if op == "integer-is-aligned" {
				e.Type = TypeBool
			}
			f := Function{Name: "Align", Symbol: "align", Parameters: []Value{{Name: "a", Type: typ}, {Name: "b", Type: typ}}, Result: e.Type, Body: []Statement{ownedReturn(e)}}
			if err := validateIntegerAlignment(f, e); err != nil {
				t.Fatal(err)
			}
			m := testRecordModule()
			m.Functions = append(m.Functions, f)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			m, err = Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = EmitCPP(m); err != nil {
				t.Fatal(err)
			}
			for _, change := range []func(*Expression){
				func(e *Expression) { e.Op = "integer-unknown" }, func(e *Expression) { e.Name = "extra" }, func(e *Expression) { e.Target = "extra" }, func(e *Expression) { e.Value = "0" }, func(e *Expression) { e.Operator = "align" }, func(e *Expression) { e.Intrinsic = "extra" }, func(e *Expression) { e.Fields = []string{"ok"} }, func(e *Expression) { e.TypeArguments = []Type{typ} }, func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = TypeString }, func(e *Expression) { e.Arguments = append(append([]Expression{}, e.Arguments...), e.Arguments[0]) },
			} {
				bad := e
				change(&bad)
				if validateIntegerAlignment(f, bad) == nil {
					t.Fatal("malformed alignment accepted", bad)
				}
			}
		}
	}
	for _, constraint := range []string{"unsignedInteger", "integer", "signedInteger", "number", "comparable", ""} {
		typ := Type("parameter:T")
		f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}}
		for _, op := range integerAlignmentOps {
			e := Expression{Op: op, Type: integerSafeResultType(typ), Arguments: []Expression{{Op: "variable", Type: typ}}}
			if op != "integer-bit-ceil-checked" {
				e.Arguments = append(e.Arguments, e.Arguments[0])
			}
			if op == "integer-is-aligned" {
				e.Type = TypeBool
			}
			if (validateIntegerAlignment(f, e) == nil) != (constraint == "unsignedInteger") {
				t.Fatal(constraint, op)
			}
		}
	}
	for _, typ := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeF32, TypeBool} {
		e := Expression{Op: "integer-bit-ceil-checked", Type: integerSafeResultType(typ), Arguments: []Expression{{Op: "variable", Type: typ}}}
		if validateIntegerAlignment(Function{}, e) == nil {
			t.Fatal("non-unsigned input accepted", typ)
		}
	}
}

func TestIntegerAlignmentStaging(t *testing.T) {
	e := Expression{Op: "integer-align-up", Type: integerSafeResultType(TypeU64), Arguments: []Expression{{Op: "call", Type: TypeU64}, {Op: "call", Type: TypeU64}}}
	code := emitCPPIntegerAlignment(e, []string{"Value()", "Boundary()"})
	if strings.Count(code, "Value()") != 1 || strings.Count(code, "Boundary()") != 1 || strings.Index(code, "Value()") > strings.Index(code, "Boundary()") || !strings.Contains(code, "const std::uint64_t kir_integer_left = Value();") || needsCPPSequencing(e, map[string]bool{}) || cppReadOnlyOperand(e) {
		t.Fatal(code)
	}
	e.Arguments = []Expression{{Op: "variable", Name: "a", Type: TypeU64}, {Op: "constant", Type: TypeU64, Value: "8"}}
	if !cppReadOnlyOperand(e) {
		t.Fatal("pure alignment treated as mutating")
	}
	m := testRecordModule()
	out, err := EmitCPP(m)
	if err != nil || strings.Contains(string(out), "kir_integer_alignment") {
		t.Fatal("unused alignment helper", err)
	}
	m.Functions = append(m.Functions, Function{Name: "Align", Symbol: "align", Parameters: []Value{{Name: "a", Type: TypeU64}}, Result: e.Type, Body: []Statement{ownedReturn(e)}})
	out, err = EmitCPP(m)
	if err != nil || !strings.Contains(string(out), "kir_integer_alignment<") {
		t.Fatal("missing alignment helper", err)
	}
}
