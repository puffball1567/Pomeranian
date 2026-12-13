package kir

import (
	"bytes"
	"strings"
	"testing"
)

func sharedControlModule(element Type) Module {
	owner, weak := SharedBoxType(element), WeakBoxType(element)
	payload := Expression{Op: "constant", Type: element, Value: "1"}
	if element == TypeBool {
		payload.Value = "true"
	}
	p := ownedVar("p", owner)
	w := ownedVar("w", weak)
	snapshot := RecordType([]RecordField{{Name: "ok", Type: TypeBool}, {Name: "value", Type: element}})
	read := Expression{Op: "weak-read", Type: snapshot, Arguments: []Expression{w}}
	condition := Expression{Op: "shared-has", Type: TypeBool, Arguments: []Expression{p}}
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	return Module{Version: Version, Name: "shared_controls", Memory: MemoryHosted, Entry: "entry", Functions: []Function{
		{Name: "Copy", Symbol: "copy", Parameters: []Value{{Name: "p", Type: owner}}, Result: owner, Body: []Statement{{Op: "while", Condition: ptrExpression(effectBool(false)), Body: []Statement{ownedReturn(p)}}, ownedReturn(p)}},
		{Name: "Observe", Symbol: "observe", Parameters: []Value{{Name: "w", Type: weak}}, Result: weak, Body: []Statement{{Op: "switch", Value: &zero, Cases: []SwitchCase{{Default: true, Body: []Statement{ownedReturn(w)}}}}}},
		{Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{
			ownedDeclare("p", Expression{Op: "shared-new", Type: owner, Arguments: []Expression{payload}}),
			ownedDeclare("w", Expression{Op: "weak-new", Type: weak, Arguments: []Expression{p}}),
			{Op: "while", Condition: &condition, Body: []Statement{
				{Op: "switch", Value: &zero, Cases: []SwitchCase{{Default: true, Body: []Statement{ownedDeclare("alias", ownedCall("copy", owner, p)), ownedDiscard(read), ownedAssign("p", Expression{Op: "shared-nil", Type: owner}), {Op: "continue"}}}}},
			}}, ownedDiscard(read), ownedReturn(zero),
		}},
	}}
}
func TestSharedControlsTransport(t *testing.T) {
	for _, element := range ownedTestTypes {
		m := sharedControlModule(element)
		for _, f := range InferOwnership(m).Functions[:2] {
			if f.Parameters[0].Ownership != OwnershipBorrow {
				t.Fatal("copy/return must preserve borrow", f.Name)
			}
		}
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(element, err)
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(decoded)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("shared control transport", err)
		}
		cpp, err := EmitCPP(decoded)
		if err != nil || !strings.Contains(string(cpp), "std::weak_ptr<const ") {
			t.Fatal(element, err)
		}
		if _, err := EmitGo(decoded, "sample"); err == nil {
			t.Fatal("shared Go emission must stay rejected")
		}
	}
}
func TestSharedControlsKeepOtherProofsClosed(t *testing.T) {
	f := Function{}
	for _, element := range ownedTestTypes {
		for _, typ := range []Type{SharedBoxType(element), WeakBoxType(element)} {
			if !borrowedControlValueType(f, typ) || scalarLoopValueType(f, typ) {
				t.Fatal("control admission must not change generic copyability", typ)
			}
		}
	}
	for _, edit := range []func(*Module){
		func(m *Module) { m.Memory = "" },
		func(m *Module) { m.Functions[0].Parameters[0].Ownership = OwnershipConsume },
		func(m *Module) { m.Functions[0].Parameters[0].Ownership = OwnershipBorrowMut },
		func(m *Module) { m.Functions[0].ExportC = true },
		func(m *Module) { m.Functions[1].Parameters[0].Ownership = OwnershipConsume },
	} {
		m := sharedControlModule(TypeI64)
		edit(&m)
		if err := Validate(m); err == nil {
			t.Fatal("unimplemented shared boundary opened")
		}
	}
	for _, typ := range []Type{SharedBoxType(TypeString), WeakBoxType(TypeC128), SharedBoxType(SharedBoxType(TypeI64)), RecordType([]RecordField{{Name: "p", Type: SharedBoxType(TypeI64)}}), TaskType(SharedBoxType(TypeI64))} {
		if borrowedControlValueType(f, typ) {
			t.Fatal("unsupported shared/control shape admitted", typ)
		}
	}
}
