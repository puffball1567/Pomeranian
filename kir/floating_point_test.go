package kir

import (
	"math"
	"strings"
	"testing"
)

func TestFloatingPointConstants(t *testing.T) {
	for _, tpe := range []Type{TypeF32, TypeF64} {
		for _, text := range []string{"0", "-0.0", ".5", "1.", "1.25e-2", "9007199254740993"} {
			v, err := floatingConstant(tpe, text)
			if err != nil || text == "-0.0" && !math.Signbit(v) {
				t.Fatalf("%s %s: %v", tpe, text, err)
			}
			if !strings.Contains(cppFloatingLiteral(tpe, text), "p") {
				t.Fatal("literal must emit exact binary value as hexadecimal")
			}
		}
		for _, text := range []string{"NaN", "Inf", "1e999", "1e-999", "0x1p0", "1_0.5", "1.0;bad", "+1.0", "1e+"} {
			if _, err := floatingConstant(tpe, text); err == nil {
				t.Fatalf("accepted %s %q", tpe, text)
			}
		}
	}
	if _, err := floatingConstant(TypeF32, "3.5e38"); err == nil {
		t.Fatal("accepted float32 literal overflow")
	}
	for _, value := range []struct {
		typ  Type
		text string
	}{{TypeF32, "1.401298464324817e-45"}, {TypeF64, "4.9406564584124654e-324"}} {
		if _, err := floatingConstant(value.typ, value.text); err != nil {
			t.Fatal("rejected representable subnormal", err)
		}
	}
}

func TestFloatingPointValidationAndEmission(t *testing.T) {
	for _, typ := range []Type{TypeF32, TypeF64} {
		v := Expression{Op: "constant", Type: typ, Value: "-0.0"}
		m := Module{Version: Version, Name: "float", Entry: "result", Functions: []Function{{Name: "Result", Symbol: "result", Result: typ, ExportC: true, Body: []Statement{{Op: "return", Value: &v}}}}}
		if err := Validate(m); err != nil {
			t.Fatal(err)
		}
		cpp, err := EmitCPP(m)
		if err != nil || !strings.Contains(string(cpp), "IEEE binary32/binary64") || !strings.Contains(string(cpp), "-0x0p+00") {
			t.Fatalf("float emission: %v", err)
		}
		code, err := EmitExecutable(m, BackendCPP)
		if err != nil || !strings.Contains(string(code), "%.") {
			t.Fatal("executable must print the floating result, not convert to an integer")
		}
		header, err := EmitCABIHeader(m)
		if err != nil || !strings.Contains(string(header), cppType(typ)+" result(void)") {
			t.Fatal("float C ABI header", err)
		}
		if _, err := EmitGo(m, "sample"); err == nil {
			t.Fatal("unimplemented retained Go lowering must reject floats")
		}
		for _, op := range []string{"+", "-", "*", "/", "==", "!=", "<", "<=", ">", ">="} {
			e := Expression{Op: "binary", Operator: op, Type: typ, Arguments: []Expression{v, v}}
			if strings.Contains(" == != < <= > >= ", " "+op+" ") {
				e.Type = TypeBool
			}
			if !validBinary(e) {
				t.Fatal("valid floating operation rejected", op)
			}
		}
		for _, op := range []string{"%", "&", "|", "^", "<<", ">>", "&&"} {
			if validBinary(Expression{Op: "binary", Operator: op, Type: typ, Arguments: []Expression{v, v}}) {
				t.Fatal("invalid floating operation accepted", op)
			}
		}
		if !validUnary("-", typ, typ) || validUnary("~", typ, typ) || !convertible(TypeI64, typ) || !convertible(typ, TypeU64) || convertible(TypeBool, typ) {
			t.Fatal("incorrect floating unary/conversion rules")
		}
	}
}

func TestFloatingPointSelfComparisonIsNotReflexive(t *testing.T) {
	for _, op := range []string{"==", "!=", "<", "<=", ">", ">="} {
		e := Expression{Op: "binary", Type: TypeBool, Operator: op, Arguments: []Expression{{Op: "variable", Type: TypeF64, Name: "x"}, {Op: "variable", Type: TypeF64, Name: "x"}}}
		code, err := emitCPPExpression(e, map[string]string{"x": "p0"}, nil)
		if err != nil || !strings.Contains(code, "kir_float_") || !strings.Contains(code, "p0, p0") {
			t.Fatal("floating self-comparison incorrectly folded", code, err)
		}
	}
}
