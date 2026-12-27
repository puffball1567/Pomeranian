package kir

import (
	"bytes"
	"strings"
	"testing"
)

func taskTestModule() Module {
	worker := Function{Name: "Work", Symbol: "work", Parameters: []Value{{Name: "n", Type: TypeU32}}, Result: TypeU32,
		Body: []Statement{ownedReturn(effectBinary("+", TypeU32, ownedVar("n", TypeU32), effectConstant(1)))}}
	start := Expression{Op: "task-start", Type: TaskType(TypeU32), Arguments: []Expression{callableRef("work", []Type{TypeU32}, TypeU32), effectConstant(7)}}
	p := ownedVar("task", start.Type)
	join := Expression{Op: "task-join", Type: RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeU32}}), Arguments: []Expression{p}}
	return Module{Version: Version, Name: "tasks", Memory: MemoryHosted, Entry: "result", Functions: []Function{worker,
		{Name: "Read", Symbol: "read", Parameters: []Value{{Name: "task", Type: start.Type}}, Result: join.Type, Body: []Statement{ownedReturn(join)}},
		{Name: "Result", Symbol: "result", Result: TypeU32, ExportC: true, Body: []Statement{ownedDeclare("task", start), ownedDeclare("snapshot", join),
			ownedReturn(Expression{Op: "record-field", Type: TypeU32, Name: "value", Arguments: []Expression{ownedVar("snapshot", join.Type)}})}},
	}}
}

func TestTasksValidationAndEmission(t *testing.T) {
	m := taskTestModule()
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	after, _, err := Encode(decoded)
	if err != nil || !bytes.Equal(data, after) {
		t.Fatal("task round trip changed canonical KIR", err)
	}
	if InferOwnership(m).Functions[1].Parameters[0].Ownership != OwnershipBorrow || isMoveOnly(TaskType(TypeU32)) || !isOwnershipBearing(TaskType(TypeU32)) {
		t.Fatal("task must be copyable with inferred readonly borrow")
	}
	cpp, err := EmitCPP(m)
	if err != nil || !strings.Contains(string(cpp), "std::launch::async") || !strings.Contains(string(cpp), "std::shared_future<std::uint32_t>") || !strings.Contains(string(cpp), "// @borrows(p0)") {
		t.Fatal("task emission", err)
	}
	if strings.Contains(string(cpp), "// @moves(value)") {
		t.Fatal("a copied task argument must not promise to consume the caller's ownership")
	}
	if _, err := EmitGo(m, "sample"); err == nil {
		t.Fatal("task escaped into the retired Go profile")
	}
	for _, scalar := range ownedTestTypes {
		typ := TaskType(scalar)
		p := ownedVar("p", typ)
		for _, e := range []Expression{
			{Op: "task-nil", Type: typ},
			{Op: "task-has", Type: TypeBool, Arguments: []Expression{p}},
			{Op: "task-join", Type: RecordType([]RecordField{{"ok", TypeBool}, {"value", scalar}}), Arguments: []Expression{p}},
		} {
			if err := validateExpression(Function{}, e, map[string]Type{"p": typ}, nil, nil); err != nil {
				t.Fatal(scalar, err)
			}
		}
		if validArrayElementType(typ) || functionValueSlot(typ) || libraryValue(typ) || foreignValueType(typ) {
			t.Fatal("task escaped its checked storage profile")
		}
	}
}

func TestTasksRejections(t *testing.T) {
	for _, edit := range []func(*Module){
		func(m *Module) { m.Memory = "" },
		func(m *Module) { m.Functions[1].Parameters[0].Ownership = OwnershipBorrowMut },
		func(m *Module) { m.Functions[1].ExportC = true },
		func(m *Module) {
			m.Functions[0].Body = []Statement{ownedReturn(Expression{Op: "task-has", Type: TypeBool, Arguments: []Expression{{Op: "task-nil", Type: TaskType(TypeU32)}}})}
			m.Functions[0].Result = TypeBool
		},
		func(m *Module) { m.Functions[2].Body[0].Value.Arguments[1] = effectBool(true) },
		func(m *Module) {
			m.Functions[2].Body[0].Value.Arguments[0].Op = "function-nil"
			m.Functions[2].Body[0].Value.Arguments[0].Target = ""
		},
		func(m *Module) { m.Functions[2].Body[0].Value.Name = "unrelated" },
	} {
		m := taskTestModule()
		edit(&m)
		if Validate(m) == nil {
			t.Fatal("invalid task module accepted")
		}
	}
	// Task-worker closure checks must inspect unused locals, all branches and
	// transitive calls, not just the returned scalar expression.
	for _, op := range []string{"task-nil", "shared-nil", "function-nil"} {
		m := taskTestModule()
		typ := TaskType(TypeU32)
		if op == "shared-nil" {
			typ = SharedBoxType(TypeU32)
		} else if op == "function-nil" {
			typ = FunctionType([]Type{TypeU32}, TypeU32)
		}
		m.Functions[0].Body = append([]Statement{ownedDeclare("unused", Expression{Op: op, Type: typ})}, m.Functions[0].Body...)
		if err := Validate(m); err == nil || !strings.Contains(err.Error(), "task worker") {
			t.Fatalf("worker closure restriction missing for %s: %v", op, err)
		}
	}
}
