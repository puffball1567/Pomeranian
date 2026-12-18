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

func TestCPPFrontendNativeEnumForward(t *testing.T) {
	dir := filepath.Join("testdata", "automatic_enum_forward")
	source := automaticEnumSource(t, dir)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	dependencies, err := sourcecompiler.Dependencies(ctx, source)
	if err != nil || !slices.Equal(dependencies.NativeHeaders, []string{"opaque.hpp", "registry.hpp"}) {
		t.Fatalf("native dependencies: %v (%v)", dependencies.NativeHeaders, err)
	}
	cpp, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, spelling := range []string{"::motion::abi::State::Ready", "::motion::abi::State::Running", `#include "opaque.hpp"`, `#include "registry.hpp"`} {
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

func TestCPPFrontendNativeEnumForwardRejections(t *testing.T) {
	source := automaticEnumSource(t, filepath.Join("testdata", "automatic_enum_forward"))
	source.ModuleRoot = t.TempDir()
	source.SourceFile = filepath.Join(source.ModuleRoot, "invalid.pome")
	for _, tc := range []struct{ name, script, want string }{
		{"opaque only", `import cpp { State } from "wire";
function result(): int64 { return int64(enumValue(State.Ready)); }`, "unknown scoped C++ enum member: Ready"},
		{"unrelated forward declaration", `import cpp { State } from "orphan";
import cpp { advance } from "playback";
function result(): int64 { return int64(enumValue(advance(enumFromValue<State>(uint16(7))))); }`, "call argument type mismatch"},
		{"empty definition", `import cpp { State } from "empty";
import cpp { advance } from "playback";
function result(): int64 { return int64(enumValue(advance(enumFromValue<State>(uint16(7))))); }`, "call argument type mismatch"},
		{"ambiguous definition", `import cpp { State } from "wire";
import cpp { State as Variant } from "variant";
import cpp { advance } from "playback";
function result(): int64 { return int64(enumValue(advance(enumFromValue<State>(uint16(7))))); }`, "call argument type mismatch"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(source.SourceFile, []byte(tc.script), 0600); err != nil {
				t.Fatal(err)
			}
			out, err := sourcecompiler.Generate(context.Background(), source, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q without output: %v", tc.want, err)
			}
		})
	}
}
