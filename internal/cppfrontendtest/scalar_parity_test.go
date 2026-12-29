package cppfrontendtest

import (
	"context"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

// Derive the expected result from the selected target's C++ implementation.
func checkScalarParity(t *testing.T, fixture string, referenceFlags ...string) {
	t.Helper()
	dir := filepath.Join("testdata", fixture)
	frontend := buildFrontend(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	generated, err := sourcecompiler.Generate(ctx, sourcecompiler.Options{
		Frontend: frontend, SourceFile: filepath.Join(dir, "main.pome"), Emit: "cpp", Executable: true,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	reference := filepath.Join(dir, "reference.cpp")
	checkNativeOwnerKoichiroFlags(t, nil, reference)
	binary := filepath.Join(t.TempDir(), "reference")
	args := append([]string{"-std=c++20", "-Wall", "-Wextra", "-Werror", reference, "-o", binary}, referenceFlags...)
	if out, err := exec.CommandContext(ctx, "clang++", args...).CombinedOutput(); err != nil {
		t.Fatalf("reference: %s (%v)", out, err)
	}
	want, err := exec.CommandContext(ctx, binary).Output()
	if err != nil || len(want) == 0 {
		t.Fatalf("reference: %q (%v)", want, err)
	}
	checkMapNativeModes(t, generated, "", string(want), []string{"O0", "O2", "gcc", "asan", "valgrind", "lsan"})
}

func TestCPPFrontendAtomicLockFree(t *testing.T) {
	var flags []string
	if runtime.GOOS == "linux" {
		flags = append(flags, "-latomic")
	}
	checkScalarParity(t, "atomic_lock_free", flags...)
}

// atomicIsLockFree on an empty Atomic handle follows the C++ member call
// shape with a defined fail-stop instead of returning a presence record.
func TestCPPFrontendAtomicLockFreeEmptyHandleTraps(t *testing.T) {
	checkCPPFrontendTrap(t, `function result(): int64_t {
  const empty: Atomic<uint32_t> = null;
  return atomicIsLockFree(empty) ? 1 : 0;
}`)
}

func TestCPPFrontendSwitchPromotions(t *testing.T) {
	checkScalarParity(t, "switch_promotion")
}

func TestCPPFrontendScalarParityRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, tc := range []struct{ body, want string }{
		{`atomicIsLockFree();`, "exactly one"},
		{`let x = 7; atomicIsLockFree(x, "acquire");`, "no memory order"},
		{`const x = 7; atomicIsLockFree(x);`, "initialized mutable scalar"},
		{`atomicIsLockFree(7);`, "initialized mutable scalar"},
		{`let x = 1.0; atomicIsLockFree(x);`, "fixed-width integer or boolean"},
		{`let x: uint32_t = 7; atomicIsLockFreeChecked(x);`, "requires an Atomic handle"},
		{`const h: Atomic<uint32_t> = null; atomicIsLockFreeChecked(h, "acquire");`, "exactly one Atomic handle"},
		{`const h: Atomic<uint32_t> = null; const q: boolean = atomicIsLockFreeChecked(h);`, "mismatch"},
		{`switch(uint8_t(1)){case true:break;case 1:break;}`, "duplicate switch constant"},
		{`switch(int16_t(1)){case int8_t(-1):break;case -1:break;}`, "duplicate switch constant"},
		{`switch(uint8_t(1)){case uint64_t(2147483648):break;}`, "literal out of range"},
		{`switch(uint32_t(0)){case int8_t(-1):break;}`, "literal out of range"},
		{`switch(uint16_t(1)){case "bad":break;}`, "switch case type mismatch"},
	} {
		src := "function result(): int64_t { " + tc.body + " return 0; }"
		if _, diagnostic, err := invoke(t, frontend, src); err == nil || !strings.Contains(diagnostic, tc.want) {
			t.Errorf("%s: wanted %q, got %q (%v)", tc.body, tc.want, diagnostic, err)
		}
	}
}
