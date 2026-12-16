package kir

import (
	"strings"
	"testing"
)

func TestBitCountContract(t *testing.T) {
	for _, op := range []string{"popcount", "countLeadingZeros", "countTrailingZeros", "countLeadingOnes", "countTrailingOnes"} {
		for _, typ := range []Type{TypeU8, TypeU16, TypeU32, TypeU64} {
			e := Expression{Op: "bit-count", Operator: op, Type: TypeI64, Arguments: []Expression{{Op: "constant", Type: typ, Value: "0"}}}
			m := testRecordModule()
			m.Functions = []Function{{Name: "result", Symbol: "result", Result: TypeI64, ExportC: true, Body: []Statement{{Op: "return", Value: &e}}}}
			m.Entry = "result"
			if err := Validate(m); err != nil {
				t.Fatal(err)
			}
			out, err := EmitCPP(m)
			if err != nil || !strings.Contains(string(out), "static_cast<std::int64_t>(std::") {
				t.Fatalf("native lowering: %v", err)
			}
			if _, err := EmitGo(m, "sample"); err == nil {
				t.Fatal("unsupported backend silently accepted")
			}
			e.Type = TypeU64
			if validateBitCount(e) == nil {
				t.Fatal("wrong result accepted")
			}
			e.Type = TypeI64
			e.Arguments[0].Type = TypeI64
			if validateBitCount(e) == nil {
				t.Fatal("signed operand accepted")
			}
			e.Arguments = nil
			if validateBitCount(e) == nil {
				t.Fatal("missing operand accepted")
			}
		}
	}
	if validateBitCount(Expression{Op: "bit-count", Operator: "unknown"}) == nil {
		t.Fatal("unknown operator accepted")
	}
}
