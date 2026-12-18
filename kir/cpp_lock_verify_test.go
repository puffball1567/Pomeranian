package kir

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"os"
	"path/filepath"
	"testing"
)

func TestCPPLockContractActualVerifier(t *testing.T) {
	tool := os.Getenv("KIR_KOICHIRO")
	if tool == "" {
		t.Skip("explicit Koichiro executable required")
	}
	f := cppBorrowTestFunction()
	f.ForeignCPP.Header, f.ForeignCPP.Symbol = "adapter.hpp", "sum_locked"
	f.Parameters[0].Type, f.Result = ArrayType(4, TypeU64), TypeU64
	f.CPPCountedBy = &CPPCountedBy{Pointer: "input", Count: "count"}
	f.CPPLocks = &CPPLockContract{
		Classes: []CPPLockClass{{Mutex: "before", Name: "read_guard"}, {Mutex: "after", Name: "write_guard"}},
		Order:   &koichirochecks.LockOrder{First: "read_guard", Second: "write_guard"},
		Guarded: &CPPGuardedField{Record: "Counter", Field: "value", Mutex: "mutex"},
	}
	m := Module{Version: Version, Name: "locks", Memory: MemoryHosted, Entry: "entry", Functions: []Function{
		f, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64,
			Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "1"})}},
	}}
	root, err := filepath.Abs("../examples/koichiro-checks/native-locks")
	if err != nil {
		t.Fatal(err)
	}
	checked, err := VerifyCPPImports(context.Background(), m, CPPVerificationOptions{Koichiro: tool, IncludeRoot: root})
	if err != nil {
		t.Fatal(err)
	}
	checks, err := checked.SourceKoichiroChecks()
	if err != nil || checks&koichirochecks.Locks == 0 || len(checked.KoichiroLockOrders()) != 1 {
		t.Fatalf("missing lock obligations: %v %v", checks, err)
	}
	evidence, err := CPPImportEvidence(checked)
	if err != nil || len(evidence) != 1 || len(evidence[0].SnapshotSHA256) != 64 {
		t.Fatalf("missing frozen adapter evidence: %v %v", evidence, err)
	}
	f = checked.Functions[0]
	changed := *f.CPPLocks
	changed.Guarded = nil
	f.CPPLocks = &changed
	if validateCPPBorrowProof(f) == nil {
		t.Fatal("the original proof authorized a different lock contract")
	}
}
