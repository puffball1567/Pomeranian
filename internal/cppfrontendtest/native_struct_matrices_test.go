package cppfrontendtest

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendNativeStructMatrices(t *testing.T) {
	dir := filepath.Join("testdata", "native_struct_matrices")
	raw, diagnostics, err := invoke(t, buildFrontend(t), "", "--source-file", filepath.Join(dir, "main.pome"))
	if err != nil {
		t.Fatalf("source conversion: %v\n%s", err, diagnostics)
	}
	module, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	for _, declaration := range []string{"std::uint16_t grid[2][3];", "bool flags[2][2][2];"} {
		if !strings.Contains(string(cpp), declaration) {
			t.Fatalf("missing native array declaration %q", declaration)
		}
	}
	reference := filepath.Join(dir, "reference.cpp")
	checkNativeOwnerKoichiroFlags(t, nil, reference)
	binary := filepath.Join(t.TempDir(), "reference")
	if out, err := exec.Command("clang++", "-std=c++20", "-O2", reference, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("compile C++ reference: %v\n%s", err, out)
	}
	want, err := exec.Command(binary).Output()
	if err != nil || !strings.HasPrefix(string(want), "601\n602\n603\n604\n605\n606\n") || !strings.HasSuffix(string(want), "\n64\n") {
		t.Fatalf("reference produced %q: %v", want, err)
	}
	checkMapNativeModes(t, cpp, "", string(want), []string{"O0", "O2", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendNativeStructMatrixRejections(t *testing.T) {
	const prelude = `type Matrix = struct { cells: uint64[2][3]; }; `
	frontend := buildFrontend(t)
	for _, item := range []struct{ name, body, want string }{
		{"inner bound", `let m: Matrix = {}; m.cells[0][3] = 1; return 0;`, "constant array index out of bounds"},
		{"outer bound", `let m: Matrix = {}; return m.cells[2][0];`, "constant array index out of bounds"},
		{"incomplete store", `let m: Matrix = {}; m.cells[0] = [1, 2, 3]; return 0;`, "exactly their declared dimensions"},
		{"incomplete read", `const m: Matrix = {}; const row = m.cells[0]; return row[0];`, "native struct operand"},
		{"excessive row size", `const m: Matrix = { cells: [[1, 2, 3, 4]] }; return 0;`, "initializer exceeds member length"},
		{"nonliteral row", `const row: uint64[3] = [1, 2, 3]; const m: Matrix = { cells: [row] }; return 0;`, "requires an array literal"},
		{"rank limit", `type TooDeep = uint64[1][1][1][1][1][1][1][1][1]; return 0;`, "array rank exceeds 8"},
	} {
		t.Run(item.name, func(t *testing.T) {
			raw, diagnostics, err := invoke(t, frontend, prelude+"function result(): uint64 {"+item.body+"}")
			if err == nil {
				_, err = kir.Decode(raw)
				if err != nil {
					diagnostics = err.Error()
				}
			}
			if err == nil || !strings.Contains(diagnostics, item.want) {
				t.Fatalf("expected rejection containing %q: %v\n%s", item.want, err, diagnostics)
			}
		})
	}
}
