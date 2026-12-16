package kir

import (
	"strings"
	"testing"
)

func TestBoxBorrowContractsFollowOwnership(t *testing.T) {
	function := Function{Name: "Update", Symbol: "update", Result: TypeVoid,
		Parameters: []Value{
			{Name: "input", Type: OwnedScalarType(TypeString), Ownership: OwnershipBorrow},
			{Name: "count", Type: TypeI64, Ownership: OwnershipValue},
			{Name: "output", Type: OwnedScalarType(TypeI64), Ownership: OwnershipBorrowMut},
			{Name: "retired", Type: OwnedScalarType(TypeI64), Ownership: OwnershipConsume},
		},
		KoichiroFrees: []string{"retired"},
	}
	header, err := cppFunctionHeader(function)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(header, "@borrows(") != 2 || !strings.Contains(header, "// @borrows(p0)\n") ||
		!strings.Contains(header, "// @borrows(p2)\n") {
		t.Fatalf("expected only Box borrows to be annotated:\n%s", header)
	}
}
