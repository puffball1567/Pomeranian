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

func TestCPPFrontendNativeEnumUsing(t *testing.T) {
	dir := filepath.Join("testdata", "automatic_enum_using")
	source := automaticEnumSource(t, dir)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, spelling := range []string{"::model::v1::Mode::Ready", "::model::v1::Mode::Idle", "service::next"} {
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

func TestCPPFrontendNativeEnumUsingRejections(t *testing.T) {
	source := automaticEnumSource(t, filepath.Join("testdata", "automatic_enum_using"))
	source.ModuleRoot = t.TempDir()
	for _, tc := range []struct{ name, program, want string }{
		{"distinct identities", `import cpp { Legacy, next } from "service"; function result(): int64 { return enumValue(next(Legacy.LegacyReady)); }`, "call argument type mismatch"},
		{"unknown member", `import cpp { Mode } from "service"; function result(): int64 { return int64(enumValue(Mode.Missing)); }`, "unknown scoped C++ enum member: Missing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			options := source
			options.SourceFile = filepath.Join(source.ModuleRoot, "invalid.pome")
			if err := os.WriteFile(options.SourceFile, []byte(tc.program), 0600); err != nil {
				t.Fatal(err)
			}
			out, err := sourcecompiler.Generate(context.Background(), options, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q without output: %v", tc.want, err)
			}
		})
	}
}
