package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCPPFrontendCPPImportCompilerMemory(t *testing.T) {
	checkCPPImportCompilerMemory(t, cppImportCatalog(t), cppImportSource)
}

func checkCPPImportCompilerMemory(t *testing.T, catalogPath, source string) {
	t.Helper()
	catalog, e := os.Open(catalogPath)
	if e != nil {
		t.Fatal(e)
	}
	bindings, e := cppbindings.Decode(catalog)
	catalog.Close()
	if e != nil {
		t.Fatal(e)
	}
	prelude, e := bindings.Prelude()
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "imports.prelude")
	if e = os.WriteFile(path, prelude, 0600); e != nil {
		t.Fatal(e)
	}
	t.Setenv("ASAN_OPTIONS", "detect_leaks=0:halt_on_error=1")
	t.Setenv("UBSAN_OPTIONS", "halt_on_error=1")
	t.Setenv("LSAN_OPTIONS", "exitcode=23")
	for _, mode := range []string{"asan", "lsan", "valgrind"} {
		t.Run(mode, func(t *testing.T) {
			var flags []string
			if mode == "asan" {
				flags = []string{"-fsanitize=address,undefined", "-fno-sanitize-recover=all", "-fno-pie", "-no-pie"}
			}
			if mode == "lsan" {
				flags = []string{"-fsanitize=leak", "-fno-pie", "-no-pie"}
			}
			binary := buildFrontend(t, flags...)
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			args := []string{"--cpp-prelude", path}
			command := binary
			if mode == "valgrind" {
				command = "valgrind"
				args = append([]string{"--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=all", "--errors-for-leak-kinds=all", binary}, args...)
			}
			cmd := exec.CommandContext(ctx, command, args...)
			cmd.Stdin = strings.NewReader(source)
			data, e := cmd.Output()
			if e != nil {
				t.Fatalf("import compiler memory: %v", e)
			}
			if _, e = kir.Decode(data); e != nil {
				t.Fatal(e)
			}
		})
	}
}
