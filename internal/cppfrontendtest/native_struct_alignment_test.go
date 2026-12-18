package cppfrontendtest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendNativeStructAlignment(t *testing.T) {
	dir := filepath.Join("testdata", "native_struct_alignment")
	frontend, checker := buildFrontend(t), os.Getenv("KIR_KOICHIRO")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	source := sourcecompiler.Options{Frontend: frontend, Koichiro: checker, Emit: "cpp",
		SourceFile: filepath.Join(dir, "main.pome"), Executable: true}
	cpp, err := sourcecompiler.Generate(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, declaration := range []string{"struct alignas(64ULL)", "alignas(16ULL) std::uint16_t items[2]",
		"alignas(32ULL) std::uint8_t tail"} {
		if !strings.Contains(string(cpp), declaration) {
			t.Fatalf("expected C++ declaration %q", declaration)
		}
	}
	if strings.Contains(string(cpp), "alignas(0ULL)") {
		t.Fatal("zero alignment must retain the original type layout")
	}
	reference := filepath.Join(dir, "reference.cpp")
	checkNativeOwnerKoichiro(t, reference)
	for _, opt := range []string{"-O0", "-O2"} {
		binary := filepath.Join(t.TempDir(), "reference")
		if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror", opt, reference, "-o", binary).CombinedOutput(); err != nil {
			t.Fatalf("handwritten C++ build at %s: %v\n%s", opt, err, out)
		}
		if out, err := exec.CommandContext(ctx, binary).Output(); err != nil || string(out) != "42\n" {
			t.Fatalf("handwritten C++ result at %s: %q, %v", opt, out, err)
		}
	}
	checkMapNativeModes(t, cpp, "", "42\n", []string{"O0", "O2", "asan-O0", "asan", "valgrind-O0", "valgrind"})

	source.Executable = false
	source.Freestanding = true
	source.FreestandingMaxArrayElements, source.FreestandingMaxRecordFields = 2, 10
	checkFreestandingNativeStructObjects(t, ctx, source, "source_fn_1", "", "42\n")
}

func TestCPPFrontendNativeStructAlignmentRejections(t *testing.T) {
	frontend, checker := buildFrontend(t), os.Getenv("KIR_KOICHIRO")
	for _, tc := range []struct{ name, declaration, want string }{
		{"aggregate non-power of two", `type Bad = struct alignas(3) { value: uint64 }`, "power of two"},
		{"negative member", `type Bad = struct { value: uint64 alignas(-8) }`, "power of two"},
		{"floating argument", `type Bad = struct alignas(8.0) { value: uint64 }`, "requires an integer constant"},
		{"empty argument", `type Bad = struct alignas() { value: uint64 }`, "requires a constant expression"},
		{"runtime argument", `function Boundary(): int64 { return 64; } type Bad = struct alignas(Boundary()) { value: uint64 }`, "alignas cannot call a runtime function"},
		{"weakened aggregate", `type Bad = struct alignas(4) { value: uint64 }`, "alignment"},
		{"weakened member", `type Bad = struct { value: uint64 alignas(4) }`, "alignment"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.declaration + "\nfunction result(): int64 { return sizeOf<Bad>(); }"
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
				Frontend: frontend, Koichiro: checker, Emit: "cpp", Executable: true,
			}, strings.NewReader(source))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected alignment rejection containing %q: %v", tc.want, err)
			}
		})
	}
}
