package cppfrontendtest

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendNativeStructElements(t *testing.T) {
	dir := filepath.Join("testdata", "native_struct_elements")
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
	for _, declaration := range []string{" points[3];", " grid[2][2];", "std::uint8_t tags[2];"} {
		if !strings.Contains(string(cpp), declaration) {
			t.Fatalf("missing native array declaration %q", declaration)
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
		if err != nil || !strings.HasPrefix(string(out), "701\n702\n702\n703\n702\n704\n705\n706\n") || !strings.HasSuffix(string(out), "\n88\n") {
			t.Fatalf("reference produced %q at %s: %v", out, opt, err)
		}
		if want != "" && string(out) != want {
			t.Fatalf("reference output differs at %s: %q, want %q", opt, out, want)
		}
		want = string(out)
	}
	checkMapNativeModes(t, cpp, "", want, []string{"O0", "O2", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendNativeStructElementRejections(t *testing.T) {
	const prelude = `type Point = struct { x: uint16; }; type Other = struct { x: uint16; }; type Frame = struct { grid: Point[2][2]; };`
	program := func(body string) string { return prelude + "function result(): uint64 {" + body + "}" }
	frontend := buildFrontend(t)
	for _, item := range []struct{ name, source, want string }{
		{"const receiver", program(`const f: Frame = {}; f.grid[0][0].x = uint16(1); return 0;`), "initialized and mutable"},
		{"literal index", program(`let f: Frame = {}; f.grid[0][2].x = uint16(1); return 0;`), "constant array index out of bounds"},
		{"row assignment", program(`let f: Frame = {}; f.grid[0] = [{ x: 1 }]; return 0;`), "exactly their declared dimensions"},
		{"wrong element", program(`let f: Frame = {}; const other: Other = {}; f.grid[0][0] = other; return 0;`), "native array element assignment type mismatch"},
		{"wrong initializer", program(`const other: Other = {}; const f: Frame = { grid: [[other]] }; return 0;`), "native array initializer element type mismatch"},
		{"row escape", program(`const f: Frame = {}; const row = f.grid[0]; return 0;`), "native struct operand"},
		{"expanded storage limit", `type Wide = struct { samples: uint64[128]; }; type TooLarge = struct { rows: Wide[33]; }; function result(): uint64 { return 0; }`, "native array shape exceeds 4096 storage units"},
	} {
		t.Run(item.name, func(t *testing.T) {
			raw, diagnostics, err := invoke(t, frontend, item.source)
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
