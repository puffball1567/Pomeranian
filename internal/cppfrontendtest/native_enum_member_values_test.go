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

func TestCPPFrontendNativeEnumMemberValues(t *testing.T) {
	dir := filepath.Join("testdata", "automatic_enum_members")
	source := automaticEnumSource(t, dir)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, member := range []string{"::app::v1::Mode::Ready", "::app::v1::Mode::AlsoReady", "::app::Offset::Low", "::app::Mask::All"} {
		if !strings.Contains(string(cpp), member) {
			t.Fatalf("generated C++ is missing %s", member)
		}
	}
	reference := filepath.Join(dir, "reference.cpp")
	checkNativeOwnerKoichiro(t, reference)
	var want string
	for _, opt := range []string{"-O0", "-O2"} {
		binary := filepath.Join(t.TempDir(), "reference")
		if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror",
			opt, reference, "-o", binary).CombinedOutput(); err != nil {
			t.Fatalf("reference build: %v\n%s", err, out)
		}
		out, err := exec.CommandContext(ctx, binary).Output()
		if err != nil || len(strings.Fields(string(out))) != 6 ||
			!strings.HasSuffix(string(out), "\n42\n") || (want != "" && want != string(out)) {
			t.Fatalf("unexpected reference result at %s: %q (%v)", opt, out, err)
		}
		want = string(out)
	}
	checkMapNativeModes(t, cpp, "", want,
		[]string{"O0", "O2", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+dir)
}

func TestCPPFrontendNativeEnumMemberRejections(t *testing.T) {
	dir := filepath.Join("testdata", "automatic_enum_members")
	source := automaticEnumSource(t, dir)
	root := t.TempDir()
	source.ModuleRoot = root
	for _, tc := range []struct {
		name, program, want string
		defines             []string
	}{
		{"unknown member", `import cpp { Mode } from "modes"; function result(): int64 { return int64(enumValue(Mode.Missing)); }`,
			"unknown scoped C++ enum member: Missing", nil},
		{"unused unknown member", `import cpp { Mode } from "modes"; const Unused: Mode = Mode.Missing; function result(): int64 { return 0; }`,
			"unknown scoped C++ enum member: Missing", nil},
		{"wrong enum", `import cpp { Mode, Offset } from "modes"; function choose(): Mode { return Offset.Low; } function result(): int64 { return 0; }`,
			"return type mismatch", nil},
		{"static assertion", `import cpp { Mode } from "modes"; function result(): int64 { staticAssert(Mode.Ready != Mode.AlsoReady); return 0; }`,
			"KIR static assertion failed", nil},
		{"macro shadow", `import cpp { Mode } from "modes"; function result(): int64 { return int64(enumValue(Mode.Ready)); }`,
			"A macro conflicts with native enum member access: Ready", []string{"POME_REWRITE_ENUM"}},
		{"frontend numeric folding", `import cpp { Mode } from "modes"; const Same: boolean = Mode.Ready == Mode.AlsoReady; function result(): int64 { return 0; }`,
			"module constant evaluation of native enum values", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			options := source
			options.SourceFile = filepath.Join(root, "invalid.pome")
			options.Emit, options.Executable, options.CPPDefines = "kir", false, tc.defines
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
