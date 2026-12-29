package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestFloatingMathValidationAndEmission(t *testing.T) {
	count := 0
	for _, typ := range []Type{TypeF32, TypeF64} {
		for _, op := range []string{"abs", "floor", "ceil", "trunc", "round", "sqrt", "cbrt",
			"sin", "cos", "tan", "asin", "acos", "atan", "sinh", "cosh", "tanh", "asinh", "acosh", "atanh",
			"exp", "exp2", "expm1", "log", "log2", "log10", "log1p", "min", "max"} {
			v := Expression{Op: "variable", Name: "value", Type: typ}
			e := Expression{Op: "float-math", Type: typ, Operator: op, Arguments: []Expression{v}}
			if op == "min" || op == "max" {
				e.Op = "minmax"
				e.Arguments = append(e.Arguments, v)
			}
			entry := Expression{Op: "constant", Type: TypeI64, Value: "1"}
			m := Module{Version: Version, Name: "floatingMath", Entry: "entry", Functions: []Function{
				{Name: "Math", Symbol: "math_value", Parameters: []Value{{Name: "value", Type: typ}}, Result: typ, Body: []Statement{ownedReturn(e)}},
				{Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(entry)}},
			}}
			data, summary, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, next, err := Encode(decoded)
			if err != nil || summary != next || !bytes.Equal(data, again) {
				t.Fatal("unstable floating math transport", err)
			}
			out, err := EmitCPP(decoded)
			if err != nil {
				t.Fatal(err)
			}
			if e.Op == "float-math" && !strings.Contains(string(out), "std::"+cppFloatingMath[op]+"(p0)") {
				t.Fatal("missing floating math lowering", op)
			}
			if e.Op == "minmax" && !strings.Contains(string(out), "kir_extremum = kir_float_extremum<") {
				t.Fatal("missing checked floating extrema")
			}
			if _, err := EmitGo(decoded, "sample"); err == nil {
				t.Fatal("retained Go backend accepted floating math")
			}
			count++
		}
	}
	t.Logf("%d typed operation families, deterministic KIR transport and emission; native execution tested separately", count)
	valid := Expression{Op: "float-math", Operator: "round", Type: TypeF64, Arguments: []Expression{{Op: "constant", Type: TypeF64, Value: "1.25"}}}
	for name, change := range map[string]func(*Expression){
		"unknown":         func(e *Expression) { e.Operator = "tgamma" },
		"result width":    func(e *Expression) { e.Type = TypeF32 },
		"integer result":  func(e *Expression) { e.Type = TypeI64 },
		"integer operand": func(e *Expression) { e.Arguments[0].Type = TypeI64 },
		"missing":         func(e *Expression) { e.Arguments = nil },
		"extra":           func(e *Expression) { e.Arguments = append(e.Arguments, e.Arguments[0]) },
		"name":            func(e *Expression) { e.Name = "x" },
		"target":          func(e *Expression) { e.Target = "x" },
		"value":           func(e *Expression) { e.Value = "1" },
		"intrinsic":       func(e *Expression) { e.Intrinsic = "x" },
		"fields":          func(e *Expression) { e.Fields = []string{"x"} },
		"types":           func(e *Expression) { e.TypeArguments = []Type{TypeF64} },
	} {
		t.Run(name, func(t *testing.T) {
			bad := valid
			bad.Arguments = append([]Expression(nil), valid.Arguments...)
			change(&bad)
			if validateFloatingMath(bad) == nil {
				t.Fatal("invalid floating math accepted")
			}
		})
	}
	for _, typ := range []Type{TypeF32, TypeF64} {
		for _, op := range []string{"min", "max"} {
			v := Expression{Op: "constant", Type: typ, Value: "1.25"}
			for _, arity := range []int{1, 2, 4} {
				args := make([]Expression, arity)
				for i := range args {
					args[i] = v
				}
				if err := validateMinMax(minMax(op, typ, args...)); err != nil {
					t.Fatal(err)
				}
			}
			for _, bad := range []Expression{
				minMax(op, typ), minMax(op, typ, Expression{Op: "constant", Type: TypeI64, Value: "1"}),
				minMax(op, typ, Expression{Op: "constant", Type: typ, Value: "NaN"}),
			} {
				if validateMinMax(bad) == nil {
					t.Fatal("invalid floating extrema accepted")
				}
			}
		}
	}
	if code := emitCPPFloatingMath(valid, "next_value()"); strings.Count(code, "next_value()") != 1 {
		t.Fatal("duplicated unary argument")
	}
}
