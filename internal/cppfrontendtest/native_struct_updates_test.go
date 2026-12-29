package cppfrontendtest

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendNativeStructUpdates(t *testing.T) {
	fixture := filepath.Join("testdata", "native_struct_updates")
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
	const expected = "801\n802\n803\n804\n805\n22\n13\n13\n3\n-2\n17\n68\n"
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

func TestCPPFrontendNativeStructUpdateRejections(t *testing.T) {
	const declarations = `type Cell = struct { count: uint32; }; type Frame = struct { flag: boolean; cell: Cell; grid: uint16[2][3]; };`
	frontend := buildFrontend(t)
	for _, test := range []struct{ name, body, diagnostic string }{
		{"boolean arithmetic", `let f: Frame = {}; f.flag += true;`, "compound update requires"},
		{"aggregate arithmetic", `let f: Frame = {}; f.cell += {};`, "compound update requires"},
		{"non-arithmetic operand", `let f: Frame = {}; f.grid[1][2] += "bad";`, "field update type mismatch"},
		{"negative shift", `let f: Frame = {}; f.cell.count <<= -1;`, "negative constant shift count"},
		{"incomplete array path", `let f: Frame = {}; f.grid[0] += 1;`, "exactly their declared dimensions"},
		{"out of bounds", `let f: Frame = {}; f.grid[0][3]++;`, "constant array index out of bounds"},
		{"immutable receiver", `const f: Frame = {}; ++f.cell.count;`, "initialized and mutable"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, diagnostic, err := invoke(t, frontend, declarations+"function result(): uint64 { "+test.body+" return 0; }")
			if err == nil || !strings.Contains(diagnostic, test.diagnostic) {
				t.Fatalf("expected rejection containing %q: %v\n%s", test.diagnostic, err, diagnostic)
			}
		})
	}
}
