package cppfrontendtest

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/bindingcli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendNativeNamespaceAliasClasses(t *testing.T) {
	dir := filepath.Join("testdata", "native_namespace_classes")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	include := []string{"-I" + dir, "-I" + nativeNestedDirectory}
	var catalog, diagnostic bytes.Buffer
	args := []string{"-plan", filepath.Join(dir, "selections.json"), "-I", dir, "-I", nativeNestedDirectory}
	if err := bindingcli.Run(ctx, args, &catalog, &diagnostic); err != nil {
		t.Fatalf("discovery: %v\n%s", err, diagnostic.String())
	}
	bindings := filepath.Join(t.TempDir(), "bindings.json")
	if err := os.WriteFile(bindings, catalog.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	source := automaticEnumSource(t, dir)
	dependencies, err := sourcecompiler.Dependencies(ctx, source)
	if err != nil || !slices.Equal(dependencies.NativeHeaders, []string{"api.hpp"}) {
		t.Fatalf("project-selected header dependency: %+v, %v", dependencies, err)
	}
	cpp, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("explicit-catalog-parity", func(t *testing.T) {
		explicit := source
		explicit.CPPHeaders, explicit.CPPBindings = nil, bindings
		legacy, err := sourcecompiler.GenerateChecked(ctx, explicit, nil)
		if err != nil || !bytes.Equal(legacy, cpp) {
			t.Fatalf("project selections generated different C++ from the explicit catalog: %v", err)
		}
	})
	for _, symbol := range []string{"native_vault::Vault::Entry::State::Ready", "&native_vault::Vault::Entry::make", "&::counters::live_count"} {
		if !strings.Contains(string(cpp), symbol) {
			t.Fatalf("generated C++ is missing %s", symbol)
		}
	}
	reference := filepath.Join(dir, "reference.cpp")
	checkNativeOwnerKoichiroFlags(t, include, reference)
	const want = "42\n7\n44\n0\n2\n"
	for _, opt := range []string{"-O0", "-O2"} {
		binary := filepath.Join(t.TempDir(), "reference")
		flags := append([]string{"-std=c++20", "-Wall", "-Wextra", "-Werror", opt}, include...)
		if out, err := exec.CommandContext(ctx, "clang++", append(flags, reference, "-o", binary)...).CombinedOutput(); err != nil {
			t.Fatalf("reference build: %v\n%s", err, out)
		}
		if out, err := exec.CommandContext(ctx, binary).CombinedOutput(); err != nil || string(out) != want {
			t.Fatalf("reference at %s: %q (%v)", opt, out, err)
		}
	}
	checkMapNativeModes(t, cpp, "", want, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, include...)
}
