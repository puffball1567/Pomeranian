package cppfrontendtest

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendNativeIndexedOffsets(t *testing.T) {
	dir := filepath.Join("testdata", "native_indexed_offsets")
	raw, diagnostic, err := invoke(t, buildFrontend(t), "", "--source-file", filepath.Join(dir, "main.pome"))
	if err != nil {
		t.Fatalf("source conversion: %v\n%s", err, diagnostic)
	}
	module, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{"offsetof(kir_layout_type, cells[1][2])", "offsetof(kir_layout_type, axes[2])", "static_assert("} {
		if !strings.Contains(string(cpp), fragment) {
			t.Fatalf("missing native layout expression %q", fragment)
		}
	}
	reference := filepath.Join(dir, "reference.cpp")
	checkNativeOwnerKoichiroFlags(t, nil, reference)
	var want string
	for _, opt := range []string{"-O0", "-O2"} {
		binary := filepath.Join(t.TempDir(), "reference")
		if out, err := exec.Command("clang++", "-std=c++20", opt, reference, "-o", binary).CombinedOutput(); err != nil {
			t.Fatalf("compile C++ reference at %s: %v\n%s", opt, err, out)
		}
		out, err := exec.Command(binary).Output()
		if err != nil || (want != "" && want != string(out)) {
			t.Fatalf("reference at %s produced %q, previous output %q: %v", opt, out, want, err)
		}
		want = string(out)
	}
	if len(strings.Split(strings.TrimSpace(want), "\n")) != 5 {
		t.Fatalf("expected five reference results, got %q", want)
	}
	checkMapNativeModes(t, cpp, "", want, []string{"O0", "O2", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendNativeIndexedOffsetRejections(t *testing.T) {
	const declarations = `type Cell = struct { x: uint64; }; type Frame = struct { grid: Cell[2][3]; flag: boolean; };`
	frontend := buildFrontend(t)
	for _, test := range []struct{ path, diagnostic string }{
		{"grid[2][0]", "offsetOf array index out of bounds"},
		{"grid[0][3]", "offsetOf array index out of bounds"},
		{"grid[0][0][0]", "offsetOf indices require a native struct array member dimension"},
		{"flag[0]", "offsetOf indices require a native struct array member dimension"},
		{"grid[0].x", "requires record or union members"},
		{"grid[0][0].missing", "unknown native struct member"},
		{"grid[-1][0]", ""},
		{"grid[0.5][0]", ""},
		{"grid[index][0]", ""},
		{"grid[choose()][0]", "cannot call a runtime function"},
	} {
		t.Run(test.path, func(t *testing.T) {
			source := declarations + `function choose(): int64 { return 0; }
function result(): int64 { const index: int64 = 1; return offsetOf<Frame>(` + test.path + `); }`
			_, diagnostic, err := invoke(t, frontend, source)
			if err == nil || diagnostic == "" || !strings.Contains(diagnostic, test.diagnostic) {
				t.Fatalf("expected source rejection containing %q: %v\n%s", test.diagnostic, err, diagnostic)
			}
		})
	}
}
