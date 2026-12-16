package kir

import (
	"strings"
	"testing"
)

func TestIntegerConversionContracts(t *testing.T) {
	integers := []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64}
	for _, from := range integers {
		for _, to := range integers {
			for _, op := range []string{"integer-convert-checked", "integer-convert-saturating"} {
				e := Expression{Op: op, Type: to, Arguments: []Expression{{Op: "variable", Name: "input", Type: from}}}
				if op == "integer-convert-checked" {
					e.Type = integerSafeResultType(to)
				}
				f := Function{Name: "Convert", Symbol: "convert", Result: e.Type, Parameters: []Value{{Name: "input", Type: from}}, Body: []Statement{ownedReturn(e)}}
				if err := validateIntegerConversion(f, e); err != nil {
					t.Fatal(from, to, op, err)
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
					func(e *Expression) { e.Name = "extra" }, func(e *Expression) { e.Target = "extra" }, func(e *Expression) { e.Value = "0" }, func(e *Expression) { e.Operator = "cast" }, func(e *Expression) { e.Intrinsic = "extra" }, func(e *Expression) { e.Fields = []string{"value"} }, func(e *Expression) { e.TypeArguments = []Type{to} }, func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Arguments = append(append([]Expression{}, e.Arguments...), e.Arguments[0]) }, func(e *Expression) { e.Type = TypeBool }, func(e *Expression) { e.Arguments = []Expression{{Op: "constant", Type: TypeF64, Value: "0"}} },
				} {
					bad := e
					change(&bad)
					if validateIntegerConversion(f, bad) == nil {
						t.Fatal("malformed conversion accepted", bad)
					}
				}
			}
		}
	}
	for _, sourceConstraint := range []string{"integer", "signedInteger", "unsignedInteger", "number", "floating", "comparable", ""} {
		for _, targetConstraint := range []string{"integer", "signedInteger", "unsignedInteger", "number", "comparable", ""} {
			from, to := Type("parameter:From"), Type("parameter:To")
			f := Function{TypeParameters: []TypeParameter{{Name: "From", Constraint: sourceConstraint}, {Name: "To", Constraint: targetConstraint}}}
			for _, op := range []string{"integer-convert-checked", "integer-convert-saturating"} {
				e := Expression{Op: op, Type: to, Arguments: []Expression{{Op: "variable", Type: from}}}
				if op == "integer-convert-checked" {
					e.Type = integerSafeResultType(to)
				}
				want := integerParameterConstraint(sourceConstraint) && integerParameterConstraint(targetConstraint)
				if (validateIntegerConversion(f, e) == nil) != want {
					t.Fatal(sourceConstraint, targetConstraint, op)
				}
			}
		}
	}
}

func TestIntegerConversionStaging(t *testing.T) {
	e := Expression{Op: "integer-convert-checked", Type: integerSafeResultType(TypeI8), Arguments: []Expression{{Op: "call", Type: TypeI64}}}
	code := emitCPPIntegerConversion(e, "Build()")
	if strings.Count(code, "Build()") != 1 || !strings.Contains(code, "static_cast<std::int64_t>(Build())") || cppReadOnlyOperand(e) {
		t.Fatal(code)
	}
	e.Arguments[0].Op = "variable"
	if !cppReadOnlyOperand(e) {
		t.Fatal("pure conversion treated as mutating")
	}
	m := testRecordModule()
	out, err := EmitCPP(m)
	if err != nil || strings.Contains(string(out), "kir_integer_conversion") {
		t.Fatal("unused conversion helper", err)
	}
	m.Functions = append(m.Functions, Function{Name: "Convert", Symbol: "convert", Result: e.Type, Parameters: []Value{{Name: "input", Type: TypeI64}}, Body: []Statement{ownedReturn(Expression{Op: e.Op, Type: e.Type, Arguments: []Expression{{Op: "variable", Name: "input", Type: TypeI64}}})}})
	out, err = EmitCPP(m)
	if err != nil || !strings.Contains(string(out), "kir_integer_conversion<") {
		t.Fatal("missing conversion helper", err)
	}
}
