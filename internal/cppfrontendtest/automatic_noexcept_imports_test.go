package cppfrontendtest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/buildcli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendAutomaticComputedNoexceptImports(t *testing.T) {
	fixture, err := filepath.Abs(filepath.Join("testdata", "automatic_noexcept_imports"))
	if err != nil {
		t.Fatal(err)
	}
	opts, err := buildcli.Parse("build", []string{"-project", filepath.Join(fixture, "pomeranian.json"),
		"-frontend", buildFrontend(t), "-koichiro", os.Getenv("KIR_KOICHIRO")}, os.Stderr)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	source := opts.Native.Source
	source.Emit, source.Executable = "cpp", true
	generated, err := sourcecompiler.Generate(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(fixture, "reference.cpp"))
	if want != "42\n" {
		t.Fatalf("unexpected computed noexcept reference output: %q", want)
	}
	checkNativeModes(t, generated, "", want, nil, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"},
		"-I"+fixture, "-DPOME_NATIVE_NOTHROW=1")

	t.Run("computed false", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "false.pome")
		program := `import cpp { optionalThrow } from "packet"; function result(): int64 { return optionalThrow(1); }`
		if err := os.WriteFile(path, []byte(program), 0600); err != nil {
			t.Fatal(err)
		}
		input := source
		input.SourceFile = path
		checkComputedNoexceptRejection(t, ctx, input)
	})
	t.Run("different project macro invalidates the binding", func(t *testing.T) {
		input := source
		input.CPPDefines = []string{"POME_NATIVE_NOTHROW=0"}
		checkComputedNoexceptRejection(t, ctx, input)
	})
}

func checkComputedNoexceptRejection(t *testing.T, ctx context.Context, source sourcecompiler.Options) {
	t.Helper()
	out, err := sourcecompiler.Generate(ctx, source, nil)
	if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "Clang binding signature validation failed") || !strings.Contains(err.Error(), "noexcept") {
		t.Fatalf("expected Clang to reject the potentially throwing native declaration: %v", err)
	}
}
