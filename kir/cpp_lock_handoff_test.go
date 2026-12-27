package kir

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPLockHandoffChecksActualAdapter(t *testing.T) {
	tool := os.Getenv("KIR_KOICHIRO")
	if tool == "" {
		t.Skip("explicit Koichiro executable required")
	}
	f := cppBorrowTestFunction()
	f.ForeignCPP.Header, f.ForeignCPP.Symbol = "adapter.hpp", "sum_counter"
	f.Parameters[0].Type, f.Result = ArrayType(4, TypeU64), TypeU64
	f.CPPCountedBy = &CPPCountedBy{Pointer: "input", Count: "count"}
	f.CPPLocks = &CPPLockContract{Handoff: &CPPLockHandoff{
		Acquires:     CPPLockHelper{Helper: "enter_counter", Lock: "target->mutex"},
		RequiresLock: CPPLockHelper{Helper: "read_counter", Lock: "reader->mutex"},
		Releases:     CPPLockHelper{Helper: "leave_counter", Lock: "owner->mutex"},
	}}
	m := Module{Version: Version, Name: "handoff", Memory: MemoryHosted, Entry: "entry", Functions: []Function{
		f, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64,
			Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "1"})}},
	}}
	root, err := filepath.Abs("../examples/koichiro-checks/lock-handoff")
	if err != nil {
		t.Fatal(err)
	}
	checked, err := VerifyCPPImports(context.Background(), m, CPPVerificationOptions{Koichiro: tool, IncludeRoot: root})
	if err != nil {
		t.Fatal(err)
	}
	if len(checked.KoichiroLockRequirements()) != 1 || !checked.UsesNativeMutexes() || !checked.NeedsSourceKoichiro() {
		t.Fatal("missing generated-code lock obligations")
	}
	code, err := EmitCPP(checked)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(code), "/* @guarded_by(mutex) */ std::uint64_t value;") != 1 {
		t.Fatal("expected a single guard for the hand-off payload")
	}
	bound := checked.Functions[0]
	locks := *bound.CPPLocks
	handoff := *locks.Handoff
	handoff.Releases.Helper = "different_helper"
	locks.Handoff = &handoff
	bound.CPPLocks = &locks
	if validateCPPBorrowProof(bound) == nil {
		t.Fatal("existing proof authorized a different hand-off")
	}
}
