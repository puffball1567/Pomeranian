package kir

import (
	"strings"
	"testing"
)

func TestCPPNativeScalarPathOperations(t *testing.T) {
	frame := Type(`native-struct:Frame:[{"name":"items","type":"array:3:i32"}]`)
	receiver := ownedVar("frame", frame)
	i := ownedVar("index", TypeI32)
	rhs := ownedVar("value", TypeI32)
	names := map[string]string{"frame": "obj", "index": "i", "value": "v"}
	const target = "kir_native_field_at_3_items((obj), static_cast<std::uint64_t>(i))"
	for _, op := range []string{"", "&", "|", "^", "+", "-", "*", "/", "%", "<<", ">>"} {
		e := Expression{Op: "native-struct-array-write", Type: TypeVoid, Name: "items", Operator: op, Arguments: []Expression{receiver, i, rhs}}
		code, err := emitCPPExpression(e, names, nil)
		if err != nil {
			t.Fatal(err)
		}
		if op == "" || op == "&" || op == "|" || op == "^" {
			if code != target+" "+op+"= v" {
				t.Errorf("unexpected assignment: %s", code)
			}
		} else if !strings.Contains(code, "kir_current = kir_") || strings.Count(code, "kir_native_field_at_") != 1 {
			t.Errorf("lost checked update for %q: %s", op, code)
		}
	}
	read := Expression{Op: "native-struct-array-read", Name: "items", Type: TypeI32, Arguments: []Expression{receiver, i}}
	code, err := emitCPPExpression(read, names, nil)
	if err != nil || code != "static_cast<std::int32_t>("+target+")" {
		t.Fatalf("scalar read: %s %v", code, err)
	}
	borrow, err := emitCPPNativeStructPath(read, true, func(e Expression) (string, error) { return names[e.Name], nil })
	if err != nil || !strings.Contains(borrow, "-> auto&") || !strings.Contains(borrow, "return kir_element0;") {
		t.Fatalf("lost reference: %s %v", borrow, err)
	}
}

func TestCPPNativeScalarPathSideEffects(t *testing.T) {
	frame := Type(`native-struct:Frame:[{"name":"items","type":"array:3:i32"}]`)
	index, rhs := ownedCall("next", TypeI32), ownedCall("change", TypeI32)
	e := Expression{Op: "native-struct-array-write", Type: TypeVoid, Name: "items", Operator: "^", Arguments: []Expression{ownedVar("frame", frame), index, rhs}}
	functions := map[string]Function{
		"next": {Symbol: "next", Result: TypeI32}, "change": {Symbol: "change", Result: TypeI32},
		"make": {Symbol: "make_frame", Result: frame},
	}
	code, err := emitCPPExpression(e, map[string]string{"frame": "obj"}, functions)
	if err != nil || strings.Count(code, "next()") != 1 || strings.Count(code, "change()") != 1 || strings.Index(code, "change()") > strings.Index(code, "next()") {
		t.Fatalf("assignment order: %s %v", code, err)
	}
	read := Expression{Op: "native-struct-array-read", Type: TypeI32, Name: "items", Arguments: []Expression{ownedCall("make", frame), ownedVar("index", TypeI32)}}
	code, err = emitCPPExpression(read, map[string]string{"index": "i"}, functions)
	if err != nil || !strings.Contains(code, "auto&& kir_receiver = make_frame();") || strings.Count(code, "make_frame()") != 1 {
		t.Fatalf("receiver lifetime: %s %v", code, err)
	}
}
