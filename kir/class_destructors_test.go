package kir

import (
	"strings"
	"testing"
)

func TestClassDestructorBinding(t *testing.T) {
	typ := RecordType([]RecordField{{Name: "id", Type: TypeU32}})
	init := ownedDeclare("ticket", ownedCall("make_ticket", typ))
	call := ownedCall("close_ticket", TypeVoid, ownedVar("ticket", typ))
	cleanup := Statement{Op: "defer", Destructor: true, Value: &call}
	functions := map[string]Function{
		"close_ticket": {Name: "Close", Symbol: "close_ticket", Result: TypeVoid, Parameters: []Value{{Name: "obj", Type: typ, Ownership: OwnershipValue}}},
		"make_ticket":  {Name: "Make", Symbol: "make_ticket", Result: typ},
	}
	check := func(body ...Statement) error {
		_, err := validateStatements(Function{Name: "Use", Result: TypeVoid}, body, map[string]Type{}, functions, nil, false, false, false)
		return err
	}
	if err := check(init, cleanup); err != nil {
		t.Fatal(err)
	}
	snapshot := cleanup
	snapshot.Destructor = false
	if err := check(init, snapshot); err != nil {
		t.Fatal(err)
	}
	other := init
	other.Name = "other"
	malformed := cleanup
	malformed.Value = nil
	invalid := init
	invalid.Destructor = true
	for name, body := range map[string][]Statement{
		"missing storage":    {cleanup},
		"unrelated receiver": {init, other, cleanup},
		"duplicate guard":    {init, cleanup, cleanup},
		"no call":            {init, malformed},
		"wrong statement":    {invalid},
	} {
		if err := check(body...); err == nil || !strings.Contains(err.Error(), "destructor") {
			t.Errorf("%s: %v", name, err)
		}
	}
	fn := functions["close_ticket"]
	fn.Throws = true
	functions[fn.Symbol] = fn
	if err := check(init, cleanup); err == nil || !strings.Contains(err.Error(), "nonthrowing") {
		t.Fatal("throwing cleanup", err)
	}
}
