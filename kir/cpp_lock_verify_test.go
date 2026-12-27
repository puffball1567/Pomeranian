package kir

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"os"
	"path/filepath"
	"strings"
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
	code, err := EmitCPP(checked)
	if err != nil {
		t.Fatal(err)
	}
	for _, unexpected := range []string{"static Counter state", "class kir_scalar_ref", "class kir_owned_scalar"} {
		if strings.Contains(string(code), unexpected) {
			t.Fatalf("unexpected storage in generated lock adapter: %s", unexpected)
		}
	}
	raw, err := os.ReadFile(filepath.Join(root, "adapter.hpp"))
	if err != nil {
		t.Fatal(err)
	}
	bad := strings.Replace(string(raw), "  const std::uint64_t total = state.value;\n  pthread_mutex_unlock(&state.mutex);",
		"  pthread_mutex_unlock(&state.mutex);\n  const std::uint64_t total = state.value;", 1)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "adapter.hpp"), []byte(bad), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyCPPImports(context.Background(), m, CPPVerificationOptions{Koichiro: tool, IncludeRoot: dir}); err == nil || !strings.Contains(err.Error(), "UNGUARDED_ACCESS") {
		t.Fatalf("expected unguarded read after unlock: %v", err)
	}
	f = checked.Functions[0]
	changed := *f.CPPLocks
	changed.Guarded = nil
	f.CPPLocks = &changed
	if validateCPPBorrowProof(f) == nil {
		t.Fatal("the original proof authorized a different lock contract")
	}
}
