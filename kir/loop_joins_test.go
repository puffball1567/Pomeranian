package kir

import (
	"bytes"
	"strings"
	"testing"
)

func loopJoinModule(element Type, record bool) Module {
	m := terminalSwitchModule(element, record)
	f := &m.Functions[0]
	typ := f.Result
	fresh := *m.Functions[1].Body[0].Value
	f.Body = []Statement{{Op: "while", Condition: ptrExpression(ownedVar("flag", TypeBool)), Body: []Statement{ownedDeclare("taken", ownedVar("a", typ)), ownedAssign("a", fresh), ownedAssign("flag", effectBool(false)), {Op: "continue"}}}, ownedReturn(ownedVar("a", typ))}
	return m
}
func TestLoopJoinsTransport(t *testing.T) {
	for _, element := range ownedTestTypes {
		for _, record := range []bool{false, true} {
			m := loopJoinModule(element, record)
			inferred := InferOwnership(m)
			if inferred.Functions[0].Parameters[1].Ownership != OwnershipConsume {
				t.Fatal("loop consumption must reach caller", element, record)
			}
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(element, record, err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(decoded)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("loop transport", err)
			}
			if _, err := EmitCPP(decoded); err != nil {
				t.Fatal(err)
			}
		}
	}
}
func TestLoopJoinsExitStates(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	p := ownedVar("p", owner)
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	move := ownedDeclare("taken", p)
	reset := ownedAssign("p", ownedNew(zero))
	br := Statement{Op: "break"}
	cont := Statement{Op: "continue"}
	flag := ptrExpression(effectBool(true))
	for _, tc := range []struct {
		name       string
		body       []Statement
		diagnostic string
	}{
		{"restored fallthrough", []Statement{move, reset}, ""},
		{"restored continue", []Statement{move, reset, cont}, ""},
		{"unrestored fallthrough", []Statement{move}, "ownership backedges"},
		{"unrestored continue", []Statement{move, cont}, "ownership backedges"},
		{"conditional continue before reset", []Statement{move, {Op: "if", Condition: flag, Then: []Statement{cont}}, reset}, "ownership backedges"},
		{"conditional continue after reset", []Statement{move, reset, {Op: "if", Condition: flag, Then: []Statement{cont}}}, ""},
		{"conditional break before reset", []Statement{move, {Op: "if", Condition: flag, Then: []Statement{br}}, reset}, "used after consume"},
		{"restored break", []Statement{move, reset, br}, ""},
		{"consuming return", []Statement{move, ownedReturn(zero)}, ""},
		{"conditional consuming return", []Statement{{Op: "if", Condition: flag, Then: []Statement{move, ownedReturn(zero)}}}, ""},
		{"switch continue before reset", []Statement{move, {Op: "switch", Value: &zero, Cases: []SwitchCase{{Default: true, Body: []Statement{{Op: "if", Condition: flag, Then: []Statement{cont}}}}}}, reset}, "ownership backedges"},
		{"switch break then reset", []Statement{move, {Op: "switch", Value: &zero, Cases: []SwitchCase{{Default: true, Body: []Statement{br}}}}, reset}, ""},
		{"nested loop consumes own continue", []Statement{move, {Op: "while", Condition: ptrExpression(effectBool(false)), Body: []Statement{cont}}, reset}, ""},
		{"nested loop break cannot exit outer", []Statement{move, {Op: "while", Condition: ptrExpression(effectBool(false)), Body: []Statement{br}}}, "ownership backedges"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := stateJoinModule(Statement{Op: "while", Condition: ptrExpression(effectBool(false)), Body: tc.body})
			err := Validate(m)
			if tc.diagnostic == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
				t.Fatalf("want %s got %v", tc.diagnostic, err)
			}
		})
	}
}
func TestLoopJoinsZeroIterationAndMovedEntry(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	p := ownedVar("p", owner)
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	loop := Statement{Op: "while", Condition: ptrExpression(effectBool(false)), Body: []Statement{ownedAssign("p", ownedNew(zero)), {Op: "break"}}}
	m := stateJoinModule(loop)
	f := &m.Functions[0]
	f.Body = append(f.Body[:1], append([]Statement{ownedDeclare("before", p)}, f.Body[1:]...)...)
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "used after consume") {
		t.Fatal("zero-iteration path cannot resurrect a prior move", err)
	}
	f = &m.Functions[0]
	f.Body = append(f.Body[:len(f.Body)-1], ownedAssign("p", ownedNew(zero)), ownedReturn(ownedRead(p)))
	if err := Validate(m); err != nil {
		t.Fatal("explicit post-loop reinitialization", err)
	}
}

func TestLoopJoinsConsumingCondition(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	p := ownedVar("p", owner)
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	reset := ownedAssign("p", ownedNew(zero))
	keep := Function{
		Name: "Keep", Symbol: "keep", Result: TypeBool,
		Parameters: []Value{{Name: "p", Type: owner, Ownership: OwnershipConsume}},
		Body:       []Statement{ownedDeclare("taken", p), ownedReturn(effectBool(false))},
	}
	for _, tc := range []struct {
		name string
		body []Statement
		post []Statement
		want string
	}{
		{"restored backedge and exit", []Statement{reset, {Op: "continue"}}, []Statement{reset, ownedReturn(ownedRead(p))}, ""},
		{"return and break do not reenter", []Statement{{Op: "if", Condition: ptrExpression(effectBool(false)), Then: []Statement{ownedReturn(zero)}}, {Op: "break"}}, []Statement{ownedReturn(zero)}, ""},
		{"backedge must restore precondition state", nil, []Statement{ownedReturn(zero)}, "ownership backedges"},
		{"body starts after condition", []Statement{ownedReturn(ownedRead(p))}, []Statement{ownedReturn(zero)}, "used after consume"},
		{"false exit is after condition", []Statement{reset, {Op: "break"}}, []Statement{ownedReturn(ownedRead(p))}, "used after consume"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			loop := Statement{Op: "while", Condition: ptrExpression(ownedCall("keep", TypeBool, p)), Body: tc.body}
			m := stateJoinModule(loop)
			m.Functions[0].Body = append(m.Functions[0].Body[:2], tc.post...)
			m.Functions = append(m.Functions, keep)
			data, _, err := Encode(m)
			if tc.want != "" {
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("want %q, got %v", tc.want, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Decode(data); err != nil {
				t.Fatal(err)
			}
		})
	}
}
