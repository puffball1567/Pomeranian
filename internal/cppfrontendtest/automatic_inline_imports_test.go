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

func TestCPPFrontendAutomaticInlineImports(t *testing.T) {
	fixture, err := filepath.Abs(filepath.Join("testdata", "automatic_inline_imports"))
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
		t.Fatalf("unexpected inline namespace reference output: %q", want)
	}
	checkNativeModes(t, generated, "", want, nil, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+fixture)

	for _, tc := range []struct{ name, want string }{
		{"choose", "overloaded declaration requires an explicit signature"},
		{"clash", "overloaded declaration requires an explicit signature"},
		{"retired", "native declaration not found"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "reject.pome")
			program := `import cpp { ` + tc.name + ` } from "vendor"; function result(): int64 {return 0;}`
			if err := os.WriteFile(path, []byte(program), 0600); err != nil {
				t.Fatal(err)
			}
			input := source
			input.SourceFile = path
			out, err := sourcecompiler.Generate(ctx, input, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q, got %v", tc.want, err)
			}
		})
	}
}
