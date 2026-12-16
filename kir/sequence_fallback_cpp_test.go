package kir

import (
	"strings"
	"testing"
)

func TestCPPScalarFallbackSelection(t *testing.T) {
	f := Function{Parameters: []Value{{Name: "x", Type: TypeU32}}}
	input := ownedVar("x", TypeU32)
	item := ownedVar("item", dynamicArrayResult(TypeU32))
	ok := projectedField(item, "ok", TypeBool)
	value := projectedField(item, "value", TypeU32)
	index := ownedVar("index", TypeI64)
	for _, op := range []string{"dynamic-read", "sequence-at", "dynamic-box-read", "dynamic-box-at"} {
		t.Run(op, func(t *testing.T) {
			boxed := strings.HasPrefix(op, "dynamic-box-")
			element := TypeU32
			if boxed {
				element = OwnedScalarType(element)
			}
			source := ownedVar("source", DynamicArrayType(element))
			read := Expression{Op: op, Type: item.Type, Arguments: []Expression{source, index}}
			fallback := effectBinary("^", TypeU32, input, effectConstant(9))
			body := []Statement{ownedDeclare(item.Name, read), scalarDelete(index.Name),
				ownedReturn(selectValue(ok, value, fallback))}
			got := cppFoldSequenceFallback(f, body)
			if got[0].Type != TypeU32 || got[1].Op != "cpp-delete" || !isVariableNamed(*got[2].Value, item.Name) {
				t.Fatal("scalar selection or delete order lost")
			}
			code := emitCPPSequenceAccess(*got[0].Value, []string{"source", "*index", "x ^ 9"})
			if !strings.HasPrefix(code, "kir_sequence_or<") || strings.Count(code, "*index") != 1 ||
				strings.Contains(code, ", true>(") != boxed || strings.HasSuffix(code, ", true)") != strings.HasSuffix(op, "-at") {
				t.Fatal(code)
			}
			if body[0].Type != item.Type || body[0].Value.Op != op || len(body[0].Value.Arguments) != 2 || body[2].Value.Op != "select" {
				t.Fatal("the shared KIR was modified")
			}
		})
	}
}

func TestCPPScalarFallbackBoundaries(t *testing.T) {
	f := Function{Parameters: []Value{{Name: "x", Type: TypeU32}, {Name: "alias", Type: TypeU32, CPPAlias: "lvalue"}}}
	item := ownedVar("item", dynamicArrayResult(TypeU32))
	ok := projectedField(item, "ok", TypeBool)
	value := projectedField(item, "value", TypeU32)
	x := ownedVar("x", TypeU32)
	read := Expression{Op: "dynamic-read", Type: item.Type,
		Arguments: []Expression{ownedVar("items", DynamicArrayType(TypeU32)), x}}
	first := ownedDeclare("item", read)
	for name, fallback := range map[string]Expression{
		"call":        ownedCall("next", TypeU32),
		"alias":       ownedVar("alias", TypeU32),
		"local":       ownedVar("other", TypeU32),
		"uses result": value,
		"division":    effectBinary("/", TypeU32, x, x),
		"nested call": effectBinary("+", TypeU32, x, ownedCall("next", TypeU32)),
	} {
		body := []Statement{first, ownedReturn(selectValue(ok, value, fallback))}
		if cppFoldSequenceFallback(f, body)[0].Type != item.Type {
			t.Errorf("%s evaluated eagerly", name)
		}
	}
	ret := ownedReturn(selectValue(ok, value, x))
	for _, body := range [][]Statement{
		{first, ownedDiscard(value), ret},
		{first, ownedReturn(selectValue(ok, x, value))},
		{first, ownedReturn(selectValue(projectedField(ownedVar("other", item.Type), "ok", TypeBool), value, x))},
		{first, ownedReturn(selectValue(ok, projectedField(ownedVar("other", item.Type), "value", TypeU32), x))},
	} {
		if cppFoldSequenceFallback(f, body)[0].Type != item.Type {
			t.Error("unrelated or multiply used value folded")
		}
	}
}
