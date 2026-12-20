package kir

import (
	"strings"
	"testing"
)

func TestCPPStringOperandStaging(t *testing.T) {
	text := Expression{Op: "variable", Type: TypeString, Name: "text"}
	index := Expression{Op: "binary", Type: TypeI64, Operator: "+", Arguments: []Expression{
		{Op: "variable", Type: TypeI64, Name: "index"}, {Op: "constant", Type: TypeI64, Value: "1"},
	}}
	for _, op := range []string{"string-index", "string-slice", "string-concat", "string-equal", "string-replace-all", "string-find", "string-find-last"} {
		t.Run(op, func(t *testing.T) {
			args := []Expression{text, text}
			emitted := []string{"text", "other"}
			if op == "string-index" || op == "string-slice" {
				args[1], emitted[1] = index, "index + 1"
			}
			if op == "string-slice" || op == "string-replace-all" {
				args = append(args, args[1])
				emitted = append(emitted, "last")
			}
			result := TypeString
			switch op {
			case "string-index":
				result = TypeU8
			case "string-equal":
				result = TypeBool
			case "string-find", "string-find-last":
				result = TypeI64
			}
			e := Expression{Op: op, Type: result, Arguments: args}
			if got := emitCPPString(e, emitted); !strings.Contains(got, "const auto& kir_text_0 = text;") {
				t.Fatal(got)
			}
			// No declared effect summary can make a call safe for borrowing.
			for _, effect := range []string{"call", "indirect-call", "optional-call", "intrinsic", "future-operation"} {
				e.Arguments[len(args)-1] = Expression{Op: effect, Type: args[len(args)-1].Type}
				if got := emitCPPString(e, emitted); !strings.Contains(got, "const auto kir_text_0 = text;") {
					t.Fatalf("%s: %s", effect, got)
				}
			}
			if needsCPPSequencing(e, map[string]bool{"mutate": true}) {
				t.Fatal("string operator was staged twice")
			}
		})
	}
	search := Expression{Op: "string-find", Type: TypeI64, Arguments: []Expression{text, text, {Op: "call", Type: TypeI64, Target: "mutate"}}}
	code := emitCPPString(search, []string{"text", "needle", "mutate()"})
	if !strings.Contains(code, "const auto kir_text_0 = text;") || !strings.Contains(code, "const auto kir_text_1 = needle;") {
		t.Fatal("position must not mutate either earlier borrowed string", code)
	}
	if cppReadOnlyOperand(Expression{Op: "binary", Type: Type("parameter:T")}) {
		t.Fatal("generic operator assumed pure")
	}
	comparison := Expression{Op: "binary", Type: TypeBool, Operator: "==", Arguments: []Expression{
		{Op: "variable", Type: Type("parameter:T"), Name: "left"},
		{Op: "variable", Type: Type("parameter:T"), Name: "right"},
	}}
	if cppReadOnlyOperand(comparison) {
		t.Fatal("generic comparison assumed pure because its result is boolean")
	}
}

func TestCPPIndirectCallMovesOnlyStagedValues(t *testing.T) {
	params := []Type{TypeString, ArrayType(2, TypeString), RecordType([]RecordField{{Name: "text", Type: TypeString}}), TypeI64}
	args := []Expression{{Op: "variable", Type: FunctionType(params, TypeI64), Name: "callback"}}
	for _, typ := range params {
		args = append(args, Expression{Op: "variable", Type: typ})
	}
	code := emitIndirectCall(Expression{Op: "indirect-call", Type: TypeI64, Arguments: args}, []string{"callback", "text", "rows", "record", "number"}, true)
	for _, want := range []string{
		"auto kir_actual0 = std::string(text);",
		"auto kir_actual1 = " + cppType(params[1]) + "(rows);",
		"auto kir_actual2 = " + cppType(params[2]) + "(record);",
		"kir_callee(std::move(kir_actual0), std::move(kir_actual1), std::move(kir_actual2), kir_actual3)",
	} {
		if !strings.Contains(code, want) {
			t.Fatalf("missing %s: %s", want, code)
		}
	}
	if strings.Contains(code, "std::move(text)") || strings.Contains(code, "std::move(rows)") || strings.Contains(code, "std::move(record)") {
		t.Fatal("moved caller storage", code)
	}
}
