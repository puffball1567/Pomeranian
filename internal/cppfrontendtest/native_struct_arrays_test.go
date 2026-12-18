package cppfrontendtest

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendNativeStructArrays(t *testing.T) {
	dir := filepath.Join("testdata", "native_struct_arrays")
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
	for _, declaration := range []string{"std::uint64_t words[3];", "bool flags[3];", "std::uint16_t totals[4];"} {
		if !strings.Contains(string(cpp), declaration) {
			t.Fatalf("missing native array declaration %q", declaration)
		}
	}
	if !module.NeedsSourceKoichiro() {
		t.Fatal("native array members must require Koichiro")
	}
	reference := filepath.Join(dir, "reference.cpp")
	checkNativeOwnerKoichiroFlags(t, nil, reference)
	binary := filepath.Join(t.TempDir(), "reference")
	if out, err := exec.Command("clang++", "-std=c++20", "-O2", reference, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("compile C++ reference: %v\n%s", err, out)
	}
	want, err := exec.Command(binary).Output()
	if err != nil || !strings.HasPrefix(string(want), "301\n302\n303\n304\n") || !strings.HasSuffix(string(want), "\n65655\n") {
		t.Fatalf("reference produced %q: %v", want, err)
	}
	checkMapNativeModes(t, cpp, "", string(want), []string{"O0", "O2", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendNativeStructArrayRejections(t *testing.T) {
	const prelude = `type Frame = struct { items: uint64[2]; }; `
	frontend := buildFrontend(t)
	for _, item := range []struct{ name, source, want string }{
		{"zero extent", `type Bad = struct { values: uint64[0]; }; function result(): uint64 { return 0; }`, "nonempty fixed arrays"},
		{"inner zero extent", `type Bad = struct { values: uint64[2][0]; }; function result(): uint64 { return 0; }`, "nonempty fixed arrays"},
		{"managed element", `type Bad = struct { values: string[2]; }; function result(): uint64 { return 0; }`, "nonempty fixed arrays"},
		{"too many initializers", `const f: Frame = { items: [1, 2, 3] }; return 0;`, "initializer exceeds member length"},
		{"element width", `const f: Frame = { items: [uint8(1)] }; return 0;`, "element type mismatch"},
		{"initializer copy", `const arr: uint64[2] = [1, 2]; const f: Frame = { items: arr }; return 0;`, "requires an array literal"},
		{"constant out of range", `const f: Frame = {}; return f.items[2];`, "constant array index out of bounds"},
		{"negative constant index", `let f: Frame = {}; f.items[-1] = 1; return 0;`, "constant array index out of bounds"},
		{"noninteger index", `const f: Frame = {}; return f.items[true];`, "array index requires an integer"},
		{"immutable element", `const f: Frame = {}; f.items[0] = 1; return 0;`, "mutable"},
		{"whole member assignment", `let f: Frame = {}; f.items = [1, 2]; return 0;`, "require an element assignment"},
		{"array member value escapes", `const f: Frame = {}; const a = f.items; return a[0];`, "native struct operand"},
	} {
		t.Run(item.name, func(t *testing.T) {
			source := item.source
			if !strings.HasPrefix(source, "type ") {
				source = prelude + "function result(): uint64 {" + source + "}"
			}
			raw, diagnostics, err := invoke(t, frontend, source)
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
