package cppfrontendtest

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendNativeStructArrayLength(t *testing.T) {
	fixture := filepath.Join("testdata", "native_struct_array_length")
	raw, diagnostic, err := invoke(t, buildFrontend(t), "", "--source-file", filepath.Join(fixture, "main.pome"))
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
	const expected = "2\n701\n702\n3\n701\n702\n703\n4\n5\n7\n234\n"
	reference := filepath.Join(fixture, "reference.cpp")
	checkNativeOwnerKoichiroFlags(t, nil, reference)
	for _, opt := range []string{"-O0", "-O2"} {
		binary := filepath.Join(t.TempDir(), "reference")
		if out, err := exec.Command("clang++", "-std=c++20", opt, reference, "-o", binary).CombinedOutput(); err != nil {
			t.Fatalf("compile C++ reference at %s: %v\n%s", opt, err, out)
		}
		if out, err := exec.Command(binary).CombinedOutput(); err != nil || string(out) != expected {
			t.Fatalf("reference at %s: %v\ngot %q, want %q", opt, err, out, expected)
		}
	}
	checkMapNativeModes(t, cpp, "", expected, []string{"O0", "O2", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendNativeStructArrayLengthRejections(t *testing.T) {
	const types = `type Cell = struct { value: uint16; }; type Frame = struct { grid: Cell[2][3]; };`
	frontend := buildFrontend(t)
	for _, test := range []struct{ name, body, diagnostic string }{
		{"out of bounds", `return frame.grid[2].length;`, "constant array index out of bounds"},
		{"scalar subscript", `return frame.grid[0][0].value.length;`, "field access requires a record"},
		{"array assignment", `frame.grid.length = 1; return 0;`, "exactly their declared dimensions"},
		{"row assignment", `frame.grid[0].length = 1; return 0;`, "exactly their declared dimensions"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, diagnostic, err := invoke(t, frontend, types+"function result(): int64 { let frame: Frame = {}; "+test.body+" }")
			if err == nil || !strings.Contains(diagnostic, test.diagnostic) {
				t.Fatalf("expected rejection containing %q: %v\n%s", test.diagnostic, err, diagnostic)
			}
		})
	}
}
