package cppfrontendtest

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendNativeUnionCopy(t *testing.T) {
	dir := filepath.Join("testdata", "native_union_copy")
	source := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"),
		Emit: "cpp", Executable: true, SourceFile: filepath.Join(dir, "main.pome")}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.Generate(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, member := range []string{"timestamp", "code", "ready"} {
		if !bytes.Contains(cpp, []byte("."+member+" = l0."+member+";")) {
			t.Fatalf("missing direct %s copy", member)
		}
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(dir, "reference.cpp"))
	checkNativeModes(t, cpp, "", want, nil, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})

	source.Executable, source.Freestanding = false, true
	source.FreestandingMaxRecordFields = 1
	checkFreestandingNativeStructObjects(t, ctx, source, "source_fn_0", "", want)
}

func TestCPPFrontendNativeUnionCopyRejections(t *testing.T) {
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"), Emit: "cpp", Executable: true}
	const types = `type Payload = union { code: int16; timestamp: uint64 }
type Aligned = union alignas(32) { code: int16; timestamp: uint64 }
`
	for _, tc := range []struct{ name, body, want string }{
		{"uninitialized copy source", `let a: Payload; let b = a; return 0;`, "no proven active member"},
		{"divergent source members", `let a: Payload; if (flag) { a.code = 4; } else { a.timestamp = 9; } let b: Payload; b = a; return 0;`, "no proven active member"},
		{"inactive member after assignment", `let a: Payload = { timestamp: 9 }; let b: Payload = { code: 4 }; b = a; return uint64(b.code);`, "not proven active"},
		{"immutable destination", `let a: Payload = { timestamp: 9 }; const b = a; b = a; return 0;`, "assignment to const"},
		{"mismatched union types", `let a: Payload = { timestamp: 9 }; let b: Aligned; b = a; return 0;`, "assignment type mismatch"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program := types + "function exercise(flag: boolean): uint64 { " + tc.body +
				" } function result(): uint64 { return exercise(true); }"
			out, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(program))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected copy rejection containing %q: %v", tc.want, err)
			}
		})
	}
}
