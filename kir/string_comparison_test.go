package kir

import (
	"strings"
	"testing"
)

func TestCPPStringComparisonElementBorrow(t *testing.T) {
	pair := ArrayType(2, TypeString)
	input := ownedVar("items", pair)
	index := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	at := Expression{Op: "array-index", Type: TypeString, Arguments: []Expression{input, index}}
	cmp := Expression{Op: "string-equal", Type: TypeBool, Arguments: []Expression{at, ownedVar("expected", TypeString)}}
	code, err := emitCPPExpression(cmp, map[string]string{"items": "items", "expected": "expected"}, nil)
	if err != nil || !strings.Contains(code, "kir_array_at(items, ") || !strings.Contains(code, "const auto&") {
		t.Fatal(code, err)
	}
	cmp.Arguments[1] = Expression{Op: "call", Target: "change", Type: TypeString}
	if cppBorrowStringElement(cmp, 0) || cppStringOperandBinding(cmp, 0) != "const auto" {
		t.Fatal("later call requires a snapshot")
	}
	cmp.Arguments[1] = ownedVar("expected", TypeString)
	at.Arguments[0] = Expression{Op: "call", Target: "fresh", Type: pair}
	if cppBorrowStringElement(cmp, 0) {
		t.Fatal("borrowed an element of a temporary")
	}
	at.Arguments[0] = input
	at.Arguments[1] = Expression{Op: "call", Target: "next", Type: TypeI64}
	if cppBorrowStringElement(cmp, 0) {
		t.Fatal("borrowed through an effectful index")
	}
}

func TestCPPStringReplacementHelperSelection(t *testing.T) {
	lit := func(value string) Expression { return Expression{Op: "string-literal", Type: TypeString, Value: value} }
	list := DynamicArrayType(TypeString)
	src := ownedVar("text", TypeString)
	split := Expression{Op: "string-split", Type: list, Arguments: []Expression{src, lit("00")}}
	join := Expression{Op: "string-join", Type: TypeString, Arguments: []Expression{ownedVar("parts", list), lit("")}}
	tail := []Statement{{Op: "declare", Type: list, Name: "parts", Value: &split}, ownedReturn(join)}
	replace := Expression{Op: "string-replace", Type: TypeString, Arguments: []Expression{src, lit("00"), lit("ff")}}
	for _, tc := range []struct {
		name                 string
		body                 []Statement
		utf8, erase, replace bool
	}{
		{"unused", []Statement{ownedReturn(src)}, false, false, false},
		{"fused erase", tail, false, true, false},
		{"explicit replacement", []Statement{ownedReturn(replace)}, false, false, true},
		{"fused and utf8", tail, true, true, true},
	} {
		code := cppReplacementHelpers(Module{Functions: []Function{{Body: tc.body}}}, nil, tc.utf8)
		if strings.Contains(code, "kir_string_erase_byte(") != tc.erase || strings.Contains(code, "kir_string_replace_nonempty(") != tc.replace {
			t.Error(tc.name, code)
		}
	}
}
