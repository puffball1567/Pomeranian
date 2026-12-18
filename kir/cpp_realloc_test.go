package kir

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPReallocChecksActualAdapterWithoutVouch(t *testing.T) {
	tool := os.Getenv("KIR_KOICHIRO")
	if tool == "" {
		t.Skip("explicit Koichiro executable required")
	}
	f := cppBorrowTestFunction()
	f.ForeignCPP.Header, f.ForeignCPP.Symbol = "adapter.hpp", "grow"
	f.Parameters[0].Type, f.Result = ArrayType(4, TypeU64), TypeU64
	f.CPPCountedBy = &CPPCountedBy{Pointer: "input", Count: "count"}
	f.CPPRealloc = &CPPReallocContract{Owner: "storage", Result: "grown"}
	m := Module{Version: Version, Name: "resize", Memory: MemoryHosted, Entry: "entry", Functions: []Function{
		f, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64,
			Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "1"})}},
	}}
	root, err := filepath.Abs("../examples/koichiro-checks/native-realloc")
	if err != nil {
		t.Fatal(err)
	}
	checked, err := VerifyCPPImports(context.Background(), m, CPPVerificationOptions{Koichiro: tool, IncludeRoot: root})
	if err != nil {
		t.Fatal(err)
	}
	if checked.KoichiroReallocCount() != 1 || !checked.NeedsSourceKoichiro() {
		t.Fatal("lost the generated resize verification obligation")
	}
	body := checked.Functions[0].koichiroBorrow.snapshot
	if !strings.Contains(body, "realloc(storage, 2); "+koichirochecks.ReallocMarker) {
		t.Fatal("the frozen C++ lost its annotation")
	}
	bound := checked.Functions[0]
	bound.CPPRealloc = &CPPReallocContract{Owner: "storage", Result: "changed"}
	if validateCPPBorrowProof(bound) == nil {
		t.Fatal("existing proof authorized a different result pointer")
	}
}
