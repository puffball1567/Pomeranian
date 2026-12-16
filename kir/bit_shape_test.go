package kir

import (
	"strings"
	"testing"
)

func TestBitShapeContract(t *testing.T) {
	for _, op := range []string{"bitWidth", "bitFloor", "bitCeil", "hasSingleBit"} {
		for _, typ := range []Type{TypeU8, TypeU16, TypeU32, TypeU64} {
			result := typ
			if op == "bitWidth" {
				result = TypeI64
			}
			if op == "hasSingleBit" {
				result = TypeBool
			}
			e := Expression{Op: "bit-shape", Operator: op, Type: result, Arguments: []Expression{{Op: "constant", Type: typ, Value: "0"}}}
			m := testRecordModule()
			m.Functions = []Function{{Name: "result", Symbol: "result", Result: result, ExportC: true, Body: []Statement{{Op: "return", Value: &e}}}}
			if err := Validate(m); err != nil {
				t.Fatal(err)
			}
			out, err := EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			if op == "bitCeil" && !strings.Contains(string(out), "if (value > kir_highest_power<T>) kir_trap();") {
				t.Fatal("missing pre-call overflow guard")
			}
			if _, err := EmitGo(m, "sample"); err == nil {
				t.Fatal("unsupported backend accepted")
			}
			e.Type = TypeVoid
			if validateBitShape(e) == nil {
				t.Fatal("wrong result accepted")
			}
			e.Type = result
			e.Arguments[0].Type = TypeI64
			if validateBitShape(e) == nil {
				t.Fatal("signed input accepted")
			}
			e.Arguments = nil
			if validateBitShape(e) == nil {
				t.Fatal("missing operand accepted")
			}
		}
	}
	if validateBitShape(Expression{Operator: "unknown"}) == nil {
		t.Fatal("unknown operation accepted")
	}
}
