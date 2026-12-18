package cppfrontendtest

import (
	"context"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendAutomaticNamespaceAliases(t *testing.T) {
	dir := filepath.Join("testdata", "automatic_namespace_aliases")
	source := automaticEnumSource(t, dir)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	dependencies, err := sourcecompiler.Dependencies(ctx, source)
	if err != nil || !slices.Equal(dependencies.NativeHeaders, []string{"api.hpp", "provider.hpp"}) {
		t.Fatalf("native dependencies: %v (%v)", dependencies.NativeHeaders, err)
	}
	cpp, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, spelling := range []string{"&::api::next", "&::facade::exposed::add", "::engine::v1::control::Mode::Waiting"} {
		if !strings.Contains(string(cpp), spelling) {
			t.Fatalf("generated C++ is missing %s", spelling)
		}
	}
	reference := filepath.Join(dir, "reference.cpp")
	checkNativeOwnerKoichiro(t, reference)
	const want = "42\n7\n49\n"
	for _, opt := range []string{"-O0", "-O2"} {
		binary := filepath.Join(t.TempDir(), "reference")
		if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror", opt, reference, "-o", binary).CombinedOutput(); err != nil {
			t.Fatalf("reference build: %v\n%s", err, out)
		}
		if out, err := exec.CommandContext(ctx, binary).CombinedOutput(); err != nil || string(out) != want {
			t.Fatalf("reference at %s: %q (%v)", opt, out, err)
		}
	}
	checkMapNativeModes(t, cpp, "", want, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+dir)
}
