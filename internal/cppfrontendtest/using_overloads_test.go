package cppfrontendtest

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendUsingOverloads(t *testing.T) {
	dir := filepath.Join("testdata", "automatic_using_functions")
	source := automaticEnumSource(t, dir)
	source.SourceFile = filepath.Join(dir, "overloads.pome")
	source.CPPBindings = filepath.Join(t.TempDir(), "bindings.json")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	rawPlan, err := os.ReadFile(filepath.Join(dir, "overloads.json"))
	if err != nil {
		t.Fatal(err)
	}
	plan, err := cppbindings.DecodeDiscoveryPlan(bytes.NewReader(rawPlan))
	if err != nil {
		t.Fatal(err)
	}
	bindings, err := cppbindings.Discover(ctx, plan, cppbindings.DiscoveryOptions{IncludeDirs: []string{dir}})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(source.CPPBindings, bindings, 0600); err != nil {
		t.Fatal(err)
	}
	cpp, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, spelling := range []string{"&::service::overload", "&::service::mixed", "&::service::inspect", "const engine::v1::Mode&"} {
		if !strings.Contains(string(cpp), spelling) {
			t.Fatalf("generated C++ is missing %s", spelling)
		}
	}
	reference := filepath.Join(dir, "reference_overloads.cpp")
	checkNativeOwnerKoichiro(t, reference)
	const want = "15\n25\n6\n35\n8\n9\n"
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
		[]string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+dir)
}
