package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestTaskControlFlow(t *testing.T) {
	m := taskTestModule()
	f := &m.Functions[2]
	start := *f.Body[0].Value
	job := ownedVar("task", start.Type)
	has := Expression{Op: "task-has", Type: TypeBool, Arguments: []Expression{job}}
	empty := Expression{Op: "task-nil", Type: start.Type}
	dispatch := Statement{Op: "switch", Value: &has, Cases: []SwitchCase{
		{Values: []Expression{effectBool(true)}, Body: []Statement{
			ownedDeclare("alias", job),
			ownedAssign("task", empty),
			ownedDiscard(ownedCall("read", m.Functions[1].Result, ownedVar("alias", start.Type))),
			{Op: "continue"},
		}},
		{Default: true, Body: []Statement{ownedAssign("task", start), {Op: "break"}}},
	}}
	loop := Statement{Op: "while", Condition: &has, Body: []Statement{dispatch, {Op: "break"}}}
	f.Body = append([]Statement{f.Body[0], loop}, f.Body[1:]...)
	encoded, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Encode(decoded)
	if err != nil || !bytes.Equal(encoded, again) || !decoded.RequiresNativeThreads() {
		t.Fatal("lost task metadata or control flow", err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil || !strings.Contains(string(cpp), "std::shared_future<std::uint32_t>") {
		t.Fatal("task dispatch emission", err)
	}
	m.Memory = ""
	if Validate(m) == nil {
		t.Fatal("task in freestanding module")
	}
}

func TestTaskControlAdmission(t *testing.T) {
	for _, typ := range []Type{TaskType(TypeBool), TaskType(ArrayType(3, TypeF64)), TaskType(RecordType([]RecordField{{"key", TypeI64}}))} {
		if !borrowedControlValueType(Function{}, typ) || scalarLoopValueType(Function{}, typ) || genericCopyValueType(Function{}, typ) || isMoveOnly(typ) {
			t.Fatal("copyable task handles require direct admission", typ)
		}
		call := Expression{Op: "call", Type: TypeBool, TypeArguments: []Type{typ}}
		for _, s := range []Statement{{Op: "while", Condition: &call}, {Op: "switch", Value: &call}} {
			if err := validateControlValues(Function{}, s, borrowedControlValueType, s.Op); err == nil || !strings.Contains(err.Error(), "copyability proof") {
				t.Fatalf("task in generic arguments of %s: %v", s.Op, err)
			}
		}
	}
}
