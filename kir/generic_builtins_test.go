package kir

import (
	"bytes"
	"testing"
)

func TestGenericBuiltinContextsAndTransport(t *testing.T) {
	p := ParameterType("T")
	a, b := ownedVar("a", p), ownedVar("b", p)
	for _, constraint := range []string{"any", "comparable", "ordered", "integer", "signedInteger", "unsignedInteger", "number", "floating"} {
		f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}}
		for _, op := range []string{"min", "max"} {
			e := Expression{Op: "minmax", Operator: op, Type: p, Arguments: []Expression{a, b}}
			want := integerParameterConstraint(constraint) || numericParameterConstraint(constraint)
			if err := validateFunctionMinMax(f, e); (err == nil) != want {
				t.Fatal("minmax constraint", constraint, op, err)
			}
			if validateMinMax(e) == nil {
				t.Fatal("context-free extrema admitted T")
			}
			bad := e
			bad.Arguments = []Expression{{Op: "constant", Type: p, Value: "300"}}
			if validateFunctionMinMax(f, bad) == nil {
				t.Fatal("unresolved generic literal admitted")
			}
		}
		for op := range cppFloatingMath {
			e := Expression{Op: "float-math", Operator: op, Type: p, Arguments: []Expression{a}}
			if err := validateFunctionFloatingMath(f, e); (err == nil) != (constraint == "floating") {
				t.Fatal("math constraint", constraint, op, err)
			}
			if validateFloatingMath(e) == nil {
				t.Fatal("context-free float math admitted T")
			}
		}
		for op := range cppFloatingPredicates {
			e := Expression{Op: "float-classify", Operator: op, Type: TypeBool, Arguments: []Expression{a}}
			if err := validateFunctionFloatingClassification(f, e); (err == nil) != (constraint == "floating") {
				t.Fatal("predicate constraint", constraint, op, err)
			}
			if validateFloatingClassification(e) == nil {
				t.Fatal("context-free predicate admitted T")
			}
			e.Fields = []string{"unrelated"}
			if validateFunctionFloatingClassification(f, e) == nil {
				t.Fatal("predicate metadata admitted")
			}
		}
		for _, op := range []string{"popcount", "countLeadingZeros", "countTrailingZeros", "countLeadingOnes", "countTrailingOnes"} {
			e := Expression{Op: "bit-count", Operator: op, Type: TypeI64, Arguments: []Expression{a}}
			if err := validateFunctionBitCount(f, e); (err == nil) != (constraint == "unsignedInteger") {
				t.Fatal("bit-count constraint", constraint, op, err)
			}
			if validateBitCount(e) == nil {
				t.Fatal("context-free bit-count admitted T")
			}
			e.Fields = []string{"unrelated"}
			if validateFunctionBitCount(f, e) == nil {
				t.Fatal("bit-count metadata admitted")
			}
		}
	}
	f := Function{Name: "Low", Symbol: "low", TypeParameters: []TypeParameter{{Name: "T", Constraint: "integer"}}, Parameters: []Value{{Name: "a", Type: p}, {Name: "b", Type: p}}, Result: p, Body: []Statement{ownedReturn(Expression{Op: "minmax", Operator: "min", Type: p, Arguments: []Expression{a, b}})}}
	call := ownedCall("low", TypeI64, Expression{Op: "constant", Type: TypeI64, Value: "20"}, Expression{Op: "constant", Type: TypeI64, Value: "42"})
	call.TypeArguments = []Type{TypeI64}
	m := Module{Version: Version, Name: "generic_builtins", Memory: MemoryHosted, Entry: "entry", Functions: []Function{f, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(call)}}}}
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Encode(decoded)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("unstable generic builtin KIR", err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil || !bytes.Contains(cpp, []byte("kir_float_extremum<true>")) || bytes.Contains(cpp, []byte("__FAST_MATH__")) {
		t.Fatal("integer extrema profile or helper", err)
	}
	if _, err := EmitGo(decoded, "extrema"); err != nil {
		t.Fatal("retained integer-generic extrema emission", err)
	}
	decoded.Functions[0].TypeParameters = []TypeParameter{{Name: "T", Constraint: "number"}}
	cpp, err = EmitCPP(decoded)
	if err != nil || !bytes.Contains(cpp, []byte("__FAST_MATH__")) {
		t.Fatal("numeric extrema lost latent IEEE profile", err)
	}
}
