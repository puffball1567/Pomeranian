package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/buildcli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func automaticEnumSource(t *testing.T, dir string) sourcecompiler.Options {
	t.Helper()
	options, err := buildcli.Parse("build", []string{
		"-project", filepath.Join(dir, "pomeranian.json"), "-frontend", buildFrontend(t),
		"-koichiro", os.Getenv("KIR_KOICHIRO"), "-o", filepath.Join(t.TempDir(), "program"),
	}, os.Stderr)
	if err != nil {
		t.Fatal(err)
	}
	source := options.Native.Source
	source.Emit, source.Executable = "cpp", true
	return source
}

func TestCPPFrontendAutomaticEnumImports(t *testing.T) {
	dir := filepath.Join("testdata", "automatic_enum_imports")
	source := automaticEnumSource(t, dir)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	dependencies, err := sourcecompiler.Dependencies(ctx, source)
	if err != nil || len(dependencies.NativeHeaders) != 1 || dependencies.NativeHeaders[0] != "api.hpp" {
		t.Fatalf("C++ enum header dependency: %+v, %v", dependencies, err)
	}
	generated, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, declaration := range []string{"app::v1::Mode current;", "app::v1::Mode history[2];", "app::v1::Mode mode;"} {
		if !strings.Contains(string(generated), declaration) {
			t.Fatalf("missing native enum declaration %q", declaration)
		}
	}
	reference := filepath.Join(dir, "reference.cpp")
	checkNativeOwnerKoichiro(t, reference)
	var want string
	for _, optimization := range []string{"-O0", "-O2"} {
		binary := filepath.Join(t.TempDir(), "reference")
		if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror",
			optimization, reference, "-o", binary).CombinedOutput(); err != nil {
			t.Fatalf("reference build: %v\n%s", err, out)
		}
		out, err := exec.CommandContext(ctx, binary).Output()
		if err != nil || !strings.HasSuffix(string(out), "\n42\n") || (want != "" && string(out) != want) {
			t.Fatalf("reference at %s: %q (%v)", optimization, out, err)
		}
		want = string(out)
	}
	checkMapNativeModes(t, generated, "", want,
		[]string{"O0", "O2", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+dir)
}

func TestCPPFrontendAutomaticEnumImportRejections(t *testing.T) {
	dir := filepath.Join("testdata", "automatic_enum_imports")
	source := automaticEnumSource(t, dir)
	root := t.TempDir()
	source.ModuleRoot = root
	for _, tc := range []struct{ name, source, want string }{
		{"inferred base", `import cpp { Inferred } from "modes"; function result(): int64 { return 0; }`, "requires a fixed underlying"},
		{"unsupported underlying", `import cpp { Character } from "modes"; function result(): int64 { return 0; }`, "no exact supported underlying integer mapping"},
		{"mismatched enum", `import cpp { Mode, Other, advance } from "modes";
function result(): int64 { return int64(enumValue(advance(enumFromValue<Other>(uint16(5))))); }`, "call argument type mismatch"},
		{"duplicate alias", `import cpp { Mode as Item, Other as Item } from "modes";
function result(): int64 { return 0; }`, "duplicate C++ type import"},
		{"local collision", `import cpp { Mode } from "modes"; type Mode = uint16;
function result(): int64 { return 0; }`, "source import conflicts with declaration"},
		{"borrow requires review", `import cpp { borrow } from "modes"; function result(): int64 { return 0; }`, "by-value scalar parameters"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			options := source
			options.SourceFile = filepath.Join(root, "invalid.pome")
			if err := os.WriteFile(options.SourceFile, []byte(tc.source), 0600); err != nil {
				t.Fatal(err)
			}
			out, err := sourcecompiler.Generate(context.Background(), options, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q without output: %v", tc.want, err)
			}
		})
	}
}
