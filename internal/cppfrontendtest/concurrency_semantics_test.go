package cppfrontendtest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

// Concurrency fixtures are compared with independent handwritten C++20
// programs. Every result is a function of happens-before edges only, so the
// expected output does not depend on thread scheduling.
var concurrencyNativeModes = []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind", "tsan"}

func concurrencyFixture(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join("testdata", name)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, entry := range entries {
		b, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[entry.Name()] = string(b)
	}
	return writeSourceModules(t, files)
}

type concurrencyRejection struct{ name, source, want string }

// checkConcurrencyRejections requires each program to fail before any C++ is
// produced, so a rejected program is never executed.
func checkConcurrencyRejections(t *testing.T, cases []concurrencyRejection) {
	t.Helper()
	frontend := buildFrontend(t)
	for _, c := range cases {
		t.Run("reject/"+c.name, func(t *testing.T) {
			root := writeSourceModules(t, map[string]string{"main.pome": c.source})
			got, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
				Frontend: frontend, SourceFile: filepath.Join(root, "main.pome"), Emit: "cpp", Executable: true,
			}, nil)
			if err == nil || len(got) != 0 || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v (%d bytes), want %q", err, len(got), c.want)
			}
		})
	}
}

func TestCPPFrontendAtomicWaitProtocols(t *testing.T) {
	root := concurrencyFixture(t, "atomic_wait_protocols")
	checkAtomicNativeReferenceModes(t, root, "300\n", concurrencyNativeModes, "-pthread")
	checkConcurrencyRejections(t, []concurrencyRejection{
		{"release wait", `function result(): int64 { const a = new Atomic<int64>(0); atomicWait(a, 1, "release"); return 0; }`, "invalid for atomic-wait"},
		{"acq_rel wait", `function result(): int64 { const a = new Atomic<int64>(0); atomicWait(a, 1, "acq_rel"); return 0; }`, "invalid for atomic-wait"},
		// A local scalar cannot be changed by another thread, so waiting on
		// its current value could never return.
		{"scalar wait", `function result(): int64 { let a: int64 = 0; atomicWait(a, 0, "acquire"); return 0; }`, "require an Atomic handle"},
		{"scalar notify", `function result(): int64 { let a: int64 = 0; atomicNotifyOne(a); return 0; }`, "require an Atomic handle"},
		{"old value type", `function result(): int64 { const a = new Atomic<int32>(0); atomicWait(a, int64(0), "acquire"); return 0; }`, "storage type"},
		{"notify order", `function result(): int64 { const a = new Atomic<int64>(0); atomicNotifyAll(a, "release"); return 0; }`, "notification"},
	})
}

func TestCPPFrontendAtomicRefRequirements(t *testing.T) {
	root := concurrencyFixture(t, "atomic_ref_requirements")
	got, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: buildFrontend(t), SourceFile: filepath.Join(root, "main.pome"), Emit: "cpp", Executable: true,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "static_assert(alignof(T) >= std::atomic_ref<T>::required_alignment)") {
		t.Fatal("generated C++ does not check atomic_ref storage alignment")
	}
	checkAtomicNativeReferenceModes(t, root, "6047630273188725196\n", []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind"})
	body := func(s string) string { return `function result(): int64 { ` + s + ` return 0; }` }
	checkConcurrencyRejections(t, []concurrencyRejection{
		{"array element", body(`let a: [2]int64 = [1, 2]; atomicFetchAdd(a[0], 1);`), "initialized mutable scalar binding"},
		{"record field", `class P { v: int64 = 0; } ` + body(`let p = new P(); atomicFetchAdd(p.v, 1);`), "initialized mutable scalar binding"},
		{"temporary", body(`atomicLoad(int64(4));`), "initialized mutable scalar binding"},
		{"constant", body(`const x: int64 = 1; atomicLoad(x);`), "initialized mutable scalar binding"},
		{"before declaration", body(`atomicLoad(x); let x: int64 = 1;`), "initialized mutable scalar binding"},
		{"pointer element", body(`let v: int64 = 1; const p: CppPtr<int64> = addressOf(v); atomicFetchAdd(p[0], 2);`), "initialized mutable scalar binding"},
		{"floating payload", body(`let x: float64 = 1.0; atomicLoad(x);`), "fixed-width integer or boolean"},
		// A reference alias could reach the storage without the atomic
		// reference, so aliases and atomic storage cannot share a function.
		{"reference alias", body(`let v: int64 = 1; let e: CppRef<int64> = v; atomicFetchAdd(e, 2);`), "scalar atomic storage"},
		{"aliased expected", body(`let v: int64 = 1; let e: CppRef<int64> = v; atomicCompareExchangeRef(v, e, 5);`), "scalar atomic storage"},
		{"reference parameter", `function bump(e: CppRef<int64>): void { atomicFetchAdd(e, 1); } ` + body(`let v: int64 = 1; bump(v);`), "scalar atomic storage"},
		{"self expected", body(`let x: uint32 = 1; atomicCompareExchangeRef(x, x, 2);`), "distinct mutable"},
	})
}

func TestCPPFrontendMemoryModelRaces(t *testing.T) {
	root := concurrencyFixture(t, "memory_model_races")
	checkAtomicNativeReferenceModes(t, root, "31689632\n", concurrencyNativeModes, "-pthread")
	start := func(worker, call string) string {
		return worker + ` function result(): int64 { let v: int64 = 1; ` + call + ` return v; }`
	}
	worker := `function w(a: Atomic<int64>, b: Atomic<int64>): int64 { return 0; } `
	checkConcurrencyRejections(t, []concurrencyRejection{
		{"missing argument", worker + `function result(): int64 { const a = new Atomic<int64>(0); const j = startTask(w, a); return 0; }`, "parameter count"},
		{"argument type", worker + `function result(): int64 { const a = new Atomic<int64>(0); const b = new Atomic<int32>(0); const j = startTask(w, a, b); return 0; }`, "argument type mismatch"},
		{"too many arguments", `function w(a: int8, b: int8, c: int8, d: int8, e: int8, f: int8, g: int8, h: int8, i: int8): int64 { return 0; } function result(): int64 { const j = startTask(w, 1, 1, 1, 1, 1, 1, 1, 1, 1); return 0; }`, "one to eight arguments"},
		{"reference argument", start(`function w(e: CppRef<int64>): int64 { e = e + 1; return e; }`, `const j = startTask(w, v);`), "native alias parameters require direct calls"},
		{"pointer argument", start(`function w(p: CppPtr<int64>): int64 { return 1; }`, `const j = startTask(w, addressOf(v));`), "native alias parameters require direct calls"},
		{"closure worker", start(``, `const f = (y: int64): int64 => y; const j = startTask(f, v);`), "direct function reference"},
		{"mutable capture", start(``, `const f = (y: int64): int64 => { v = v + y; return v; };`), "capture"},
		{"string argument", start(`function w(s: string): int64 { return 1; }`, `const j = startTask(w, "text");`), "Task requires"},
		{"string local", start(`function w(x: int64): int64 { let s: string = "a"; return x; }`, `const j = startTask(w, v);`), "task worker locals"},
		{"nested task", start(`function w(x: int64): int64 { const j = startTask(w, x); return x; }`, `const j = startTask(w, v);`), "task worker locals"},
	})
}
