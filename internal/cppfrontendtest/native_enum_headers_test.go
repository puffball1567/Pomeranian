package cppfrontendtest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendNativeEnumHeaders(t *testing.T) {
	dir := filepath.Join("testdata", "automatic_enum_headers")
	source := automaticEnumSource(t, dir)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	dependencies, err := sourcecompiler.Dependencies(ctx, source)
	if err != nil || !slices.Equal(dependencies.NativeHeaders, []string{"facade.hpp", "model.hpp"}) {
		t.Fatalf("native dependencies: %v (%v)", dependencies.NativeHeaders, err)
	}
	cpp, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, spelling := range []string{"::model::v1::Mode::Ready", "model::v1::Mode current", "facade::next", "model::initial", `#include "model.hpp"`, `#include "facade.hpp"`} {
		if !strings.Contains(string(cpp), spelling) {
			t.Fatalf("generated C++ is missing %s", spelling)
		}
	}
	reference := filepath.Join(dir, "reference.cpp")
	checkNativeOwnerKoichiro(t, reference)
	const want = "42\n42\n5\n"
	for _, opt := range []string{"-O0", "-O2"} {
		binary := filepath.Join(t.TempDir(), "reference")
		if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror",
			opt, reference, "-o", binary).CombinedOutput(); err != nil {
			t.Fatalf("reference build: %v\n%s", err, out)
		}
		if out, err := exec.CommandContext(ctx, binary).CombinedOutput(); err != nil || string(out) != want {
			t.Fatalf("reference at %s: %q (%v)", opt, out, err)
		}
	}
	checkMapNativeModes(t, cpp, "", want,
		[]string{"O0", "O2", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+dir)
}

func TestCPPFrontendNativeEnumHeadersRejections(t *testing.T) {
	source := automaticEnumSource(t, filepath.Join("testdata", "automatic_enum_headers"))
	source.ModuleRoot = t.TempDir()
	source.SourceFile = filepath.Join(source.ModuleRoot, "invalid.pome")
	for _, lib := range []string{"alternate", "separate"} {
		t.Run(lib, func(t *testing.T) {
			program := `import cpp { Mode as OtherMode } from "` + lib + `";
import cpp { next } from "facade";
function result(): int64 { return int64(enumValue(next(OtherMode.Ready))); }
`
			if err := os.WriteFile(source.SourceFile, []byte(program), 0600); err != nil {
				t.Fatal(err)
			}
			out, err := sourcecompiler.Generate(context.Background(), source, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "call argument type mismatch") {
				t.Fatalf("expected type mismatch without output: %v", err)
			}
		})
	}
}
