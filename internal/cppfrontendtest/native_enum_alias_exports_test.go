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

func TestCPPFrontendNativeEnumAliasExports(t *testing.T) {
	dir := filepath.Join("testdata", "automatic_enum_alias_exports")
	source := automaticEnumSource(t, dir)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	dependencies, err := sourcecompiler.Dependencies(ctx, source)
	if err != nil || !slices.Equal(dependencies.NativeHeaders, []string{"api.hpp", "types.hpp"}) {
		t.Fatalf("native dependencies: %v (%v)", dependencies.NativeHeaders, err)
	}
	cpp, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, spelling := range []string{"::engine::v1::State::Waiting", "::engine::v1::State::Running", "engine::v1::State state", "service::advance"} {
		if !strings.Contains(string(cpp), spelling) {
			t.Fatalf("generated C++ is missing %s", spelling)
		}
	}
	reference := filepath.Join(dir, "reference.cpp")
	checkNativeOwnerKoichiro(t, reference)
	const want = "7\n42\n7\n"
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

func TestCPPFrontendNativeEnumAliasExportsRejections(t *testing.T) {
	source := automaticEnumSource(t, filepath.Join("testdata", "automatic_enum_alias_exports"))
	source.ModuleRoot = t.TempDir()
	source.SourceFile = filepath.Join(source.ModuleRoot, "invalid.pome")
	for _, tc := range []struct{ name, want string }{
		{"StatePointer", "native declaration not found"},
		{"ConstState", "native declaration not found"},
		{"LegacyAlias", "requires a scoped declaration"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program := `import cpp { ` + tc.name + ` } from "service"; function result(): int64 { return 0; }`
			if err := os.WriteFile(source.SourceFile, []byte(program), 0600); err != nil {
				t.Fatal(err)
			}
			out, err := sourcecompiler.Generate(context.Background(), source, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q without output: %v", tc.want, err)
			}
		})
	}
}
