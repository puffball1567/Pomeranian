package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestSwitchDispatchOwnership(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	p := ownedVar("p", owner)
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	consume := Function{
		Name: "Take", Symbol: "take", Result: TypeI64,
		Parameters: []Value{{Name: "p", Type: owner, Ownership: OwnershipConsume}},
		Body:       []Statement{ownedDeclare("taken", p), ownedReturn(ownedRead(ownedVar("taken", owner)))},
	}
	take := ownedCall("take", TypeI64, p)
	read := ownedRead(p)
	reset := ownedAssign("p", ownedNew(zero))
	fallback := SwitchCase{Default: true, Body: []Statement{reset}}
	group := func(body ...Statement) SwitchCase {
		return SwitchCase{Values: []Expression{zero, take}, Body: body}
	}
	for _, tc := range []struct {
		name   string
		cases  []SwitchCase
		reject bool
	}{
		{"grouped reset", []SwitchCase{group(reset), fallback}, false},
		{"grouped later match", []SwitchCase{group(ownedReturn(read)), fallback}, true},
		{"grouped second use", []SwitchCase{{Values: []Expression{take, read}, Body: []Statement{reset}}, fallback}, true},
		{"grouped miss", []SwitchCase{group(reset)}, true},
		{"default before group", []SwitchCase{{Default: true, Body: []Statement{ownedReturn(read)}}, group(reset)}, true},
		{"previous match skips later transfer", []SwitchCase{{Values: []Expression{read}, Body: []Statement{ownedReturn(read)}}, fallback, group(reset)}, false},
		{"fallthrough skips labels", []SwitchCase{{Values: []Expression{read}, Body: []Statement{ownedDeclare("gone", p)}, Fallthrough: true}, group(reset), fallback}, false},
		{"fallthrough into earlier default", []SwitchCase{{Values: []Expression{read}, Fallthrough: true}, fallback, group(reset)}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := stateJoinModule(Statement{Op: "switch", Value: &zero, Cases: tc.cases})
			m.Functions = append(m.Functions, consume)
			data, _, err := Encode(m)
			if tc.reject {
				if err == nil || !strings.Contains(err.Error(), "used after consume") {
					t.Fatalf("expected use after move, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(decoded)
			if err != nil || !bytes.Equal(again, data) {
				t.Fatal("unstable switch dispatch transport", err)
			}
			if _, err := EmitCPP(decoded); err != nil {
				t.Fatal(err)
			}
		})
	}
}
