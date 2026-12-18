package cppfrontendtest

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendNativeStructArrayValues(t *testing.T) {
	dir := filepath.Join("testdata", "native_struct_array_values")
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
	if !strings.Contains(string(cpp), "std::array<std::array<kir_native_struct_") {
		t.Fatal("expected fixed arrays of the generated native struct")
	}
	checkNativeOwnerProgram(t, cpp)
	reference := filepath.Join(dir, "reference.cpp")
	checkNativeOwnerKoichiro(t, reference)
	const expected = "101\n102\n103\n104\n102\n103\n102\n103\n105\n106\n102\n103\n106\n102\n37\n"
	for _, opt := range []string{"-O0", "-O2"} {
		binary := filepath.Join(t.TempDir(), "reference")
		if out, err := exec.Command("clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror", opt, reference, "-o", binary).CombinedOutput(); err != nil {
			t.Fatalf("C++ reference build at %s: %v\n%s", opt, err, out)
		}
		if out, err := exec.Command(binary).Output(); err != nil || string(out) != expected {
			t.Fatalf("C++ reference at %s: %q, %v", opt, out, err)
		}
	}
	checkMapNativeModes(t, cpp, "", expected, []string{"O0", "O2", "asan-O0", "asan", "valgrind-O0", "valgrind"})
}

func TestCPPFrontendNativeStructArrayValueRejections(t *testing.T) {
	const prelude = `type Point = struct { x: uint16; }; type Other = struct { x: uint16; };`
	program := func(body string) string { return prelude + "function result(): int64 {" + body + "}" }
	frontend := buildFrontend(t)
	for _, tc := range []struct {
		name, source, want string
		library            bool
	}{
		{"const member assignment", program(`const points: Point[1] = [{}]; points[0].x = 1; return 0;`), "initialized and mutable", false},
		{"const element replacement", program(`const points: Point[1] = [{}]; points[0] = {}; return 0;`), "initialized and mutable", false},
		{"constant bounds", program(`let points: Point[1] = [{}]; points[1].x = 1; return 0;`), "index out of bounds", false},
		{"incompatible element", program(`let points: Point[1] = [{}]; const other: Other = {}; points[0] = other; return 0;`), "array write type mismatch", false},
		{"wrong array shape", program(`const points: Point[2] = [{}]; return points.length;`), "array literal shape mismatch", false},
		{"storage budget", `type Block = struct { samples: uint64[128]; }; type TooLarge = Block[2][17]; function result(): int64 { return 0; }`, "native array shape exceeds", false},
		{"C ABI", prelude + `export c function read(points: Point[1]): uint16 { return points[0].x; }`, "public library parameter", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var args []string
			if tc.library {
				args = append(args, "--library")
			}
			raw, diagnostics, err := invoke(t, frontend, tc.source, args...)
			if err == nil {
				_, err = kir.Decode(raw)
				if err != nil {
					diagnostics = err.Error()
				}
			}
			if err == nil || !strings.Contains(diagnostics, tc.want) {
				t.Fatalf("expected %q: %v\n%s", tc.want, err, diagnostics)
			}
		})
	}
}
