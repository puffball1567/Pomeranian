package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendComplexValuesNativeProfile(t *testing.T) {
	data, diag, err := invoke(t, buildFrontend(t), `function result():float64{const a=complex128(1.25,2.5);return real((a*a)/complex128(3,4));}`)
	if err != nil {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	dir := t.TempDir()
	path := filepath.Join(dir, "complex.cpp")
	object := filepath.Join(dir, "complex.o")
	if err := os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("clang++", "-std=c++20", "-O0", "-c", path, "-o", object).CombinedOutput(); err != nil {
		t.Fatalf("compile: %v %s", err, out)
	}
	out, err := exec.Command("nm", "-u", object).CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	for _, symbol := range []string{"malloc", "calloc", "realloc", "free", "_Zn", "_Zd", "__cxa_throw"} {
		if strings.Contains(string(out), symbol) {
			t.Fatalf("complex arithmetic imports allocation/throw %q: %s", symbol, out)
		}
	}
	for _, flag := range []string{"-ffast-math", "-ffinite-math-only"} {
		out, err := exec.Command("clang++", "-std=c++20", flag, "-c", path, "-o", object).CombinedOutput()
		if err == nil || !strings.Contains(string(out), "do not permit fast/finite-only math") {
			t.Fatalf("floating contract not enforced for %s: %v %s", flag, err, out)
		}
	}
}
