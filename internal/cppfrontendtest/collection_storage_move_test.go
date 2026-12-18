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
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendCollectionStorageMoves(t *testing.T) {
	source, err := os.ReadFile("testdata/collection_storage_move.kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	var bindings []outBinding
	for _, binding := range optionalKnownBindings() {
		if binding.Name == "Traceuint64" || binding.Name == "Tracestring" {
			bindings = append(bindings, binding)
		}
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc",
		sourcecompiler.Options{CPPBindings: writeOutCatalog(t, bindings)})
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	const oracle = "testdata/collection_storage_move_reference.cpp"
	checkNativeOwnerKoichiro(t, oracle)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	binary := filepath.Join(t.TempDir(), "reference")
	if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", oracle, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("build handwritten C++: %v\n%s", err, out)
	}
	want, err := exec.CommandContext(ctx, binary).Output()
	if err != nil || len(strings.Fields(string(want))) != 4993 ||
		!strings.HasSuffix(string(want), "1 0 1 42\n") {
		t.Fatalf("handwritten C++ reference failed: %v (%d fields)", err, len(strings.Fields(string(want))))
	}
	checkMapNativeModes(t, cpp, "", string(want), []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"}, "-Itestdata")
}
