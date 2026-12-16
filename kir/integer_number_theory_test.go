package kir

import (
	"strings"
	"testing"
)

func TestIntegerNumberTheoryContracts(t *testing.T) {
	for _, typ := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		for _, op := range []string{"integer-midpoint", "integer-try-gcd", "integer-try-lcm"} {
			e := Expression{Op: op, Type: typ, Arguments: []Expression{{Op: "variable", Type: typ, Name: "a"}, {Op: "variable", Type: typ, Name: "b"}}}
			if op != "integer-midpoint" {
				e.Type = integerSafeResultType(typ)
			}
			f := Function{Name: "Compute", Symbol: "compute", Result: e.Type, Parameters: []Value{{Name: "a", Type: typ}, {Name: "b", Type: typ}}, Body: []Statement{ownedReturn(e)}}
			if err := validateIntegerNumberTheory(f, e); err != nil {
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
				func(e *Expression) { e.Op = "integer-unknown" }, func(e *Expression) { e.Name = "extra" }, func(e *Expression) { e.Target = "extra" }, func(e *Expression) { e.Value = "0" }, func(e *Expression) { e.Operator = "gcd" }, func(e *Expression) { e.Intrinsic = "extra" }, func(e *Expression) { e.Fields = []string{"value"} }, func(e *Expression) { e.TypeArguments = []Type{typ} }, func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = TypeBool },
				func(e *Expression) {
					e.Arguments = []Expression{{Op: "constant", Type: TypeF64}, {Op: "constant", Type: TypeF64}}
				}, func(e *Expression) { e.Arguments = append(append([]Expression{}, e.Arguments...), e.Arguments[0]) },
			} {
				bad := e
				change(&bad)
				if validateIntegerNumberTheory(f, bad) == nil {
					t.Fatal("malformed number theory operation accepted", bad)
				}
			}
		}
	}
	for _, constraint := range []string{"integer", "signedInteger", "unsignedInteger", "number", "comparable", ""} {
		typ := Type("parameter:T")
		f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}}
		for _, op := range []string{"integer-midpoint", "integer-try-gcd", "integer-try-lcm"} {
			e := Expression{Op: op, Type: typ, Arguments: []Expression{{Op: "variable", Type: typ}, {Op: "variable", Type: typ}}}
			if op != "integer-midpoint" {
				e.Type = integerSafeResultType(typ)
			}
			if (validateIntegerNumberTheory(f, e) == nil) != integerParameterConstraint(constraint) {
				t.Fatal(constraint, op)
			}
		}
	}
}

func TestIntegerNumberTheoryStaging(t *testing.T) {
	e := Expression{Op: "integer-try-lcm", Type: integerSafeResultType(TypeI64), Arguments: []Expression{{Op: "call", Type: TypeI64}, {Op: "call", Type: TypeI64}}}
	code := emitCPPIntegerNumberTheory(e, []string{"Left()", "Right()"})
	if strings.Count(code, "Left()") != 1 || strings.Count(code, "Right()") != 1 || strings.Index(code, "Left()") > strings.Index(code, "Right()") || !strings.Contains(code, "const std::int64_t kir_integer_left = Left();") || needsCPPSequencing(e, map[string]bool{}) || cppReadOnlyOperand(e) {
		t.Fatal(code)
	}
	e.Arguments = []Expression{{Op: "variable", Type: TypeI64, Name: "a"}, {Op: "constant", Type: TypeI64, Value: "1"}}
	if !cppReadOnlyOperand(e) {
		t.Fatal("pure operation treated as mutating")
	}
	m := testRecordModule()
	codeBytes, err := EmitCPP(m)
	if err != nil || strings.Contains(string(codeBytes), "kir_integer_number_theory") {
		t.Fatal("unused helper", err)
	}
	m.Functions = append(m.Functions, Function{Name: "Compute", Symbol: "compute", Result: e.Type, Parameters: []Value{{Name: "a", Type: TypeI64}}, Body: []Statement{ownedReturn(e)}})
	codeBytes, err = EmitCPP(m)
	if err != nil || !strings.Contains(string(codeBytes), "kir_integer_number_theory<") {
		t.Fatal("missing helper", err)
	}
}
