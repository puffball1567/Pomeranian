package kir

import (
	"strings"
	"testing"
)

func TestTerminalBoxTransfer(t *testing.T) {
	box := OwnedScalarType(TypeI64)
	src := ownedVar("src", box)
	guard := ownedCall("inspect", TypeBool, src)
	arm := func(name string, from Expression) []Statement {
		move := ownedDeclare(name, from)
		move.ReadOnly = true
		return []Statement{move, ownedReturn(ownedRead(ownedVar(name, box)))}
	}
	branch := Statement{Op: "if", Condition: &guard, Then: arm("yes", src), Else: arm("no", src)}
	early := branch
	early.Else = nil
	fs := map[string]Function{"inspect": {Symbol: "inspect", Result: TypeBool, Parameters: []Value{{Name: "v", Type: box, Ownership: OwnershipBorrow}}}}
	for _, body := range [][]Statement{{branch}, append([]Statement{early}, branch.Else...)} {
		var serial int
		code, err := emitCPPStatements(Function{Result: TypeI64}, body, map[string]string{"src": "source"}, map[string]Type{"src": box}, fs, &serial, 0, nil, cppContractProof{})
		check, transfer := strings.Index(code, "inspect(source)"), strings.Index(code, "std::move(source)")
		if err != nil || check < 0 || transfer < check || strings.Count(code, "std::move(source)") != 1 || strings.Count(code, ".read()") != 2 {
			t.Fatalf("guard must run once before a shared move: %v %s", err, code)
		}
		if branch.Then[1].Value.Arguments[0].Name != "yes" || branch.Else[1].Value.Arguments[0].Name != "no" {
			t.Fatal("rewrote the original return operands")
		}
	}
	marked := arm("marked", src)
	marked[0].KoichiroMove = true
	mutable := arm("mutable", src)
	mutable[0].ReadOnly = false
	for _, other := range [][]Statement{arm("no", ownedVar("other", box)), marked, mutable} {
		branch.Else = other
		if got := cppFoldTerminalBoxMove([]Statement{branch}); len(got) != 1 {
			t.Fatal("different or annotated transfers must remain distinct")
		}
	}
}
