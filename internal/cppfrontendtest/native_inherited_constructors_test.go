package cppfrontendtest

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendNativeInheritedConstructors(t *testing.T) {
	dir := filepath.Join("testdata", "native_inherited_constructors")
	source := automaticEnumSource(t, dir)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, spelling := range []string{
		"kir_native_owner<native_constructors::Owner>",
		"std::is_nothrow_constructible_v<native_constructors::Owner, std::uint16_t&>",
		"std::is_nothrow_constructible_v<native_constructors::Owner, std::uint64_t&>",
	} {
		if !strings.Contains(string(cpp), spelling) {
			t.Fatalf("generated C++ is missing %s", spelling)
		}
	}
	reference := filepath.Join(dir, "reference.cpp")
	checkNativeOwnerKoichiro(t, reference)
	binary := filepath.Join(t.TempDir(), "reference")
	args := []string{"-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", reference, "-o", binary}
	if out, err := exec.CommandContext(ctx, "clang++", args...).CombinedOutput(); err != nil {
		t.Fatalf("reference build: %v\n%s", err, out)
	}
	want, err := exec.CommandContext(ctx, binary).Output()
	if err != nil || string(want) != "32\n144\n2\n0\n2\n" {
		t.Fatalf("reference output: %q (%v)", want, err)
	}
	checkMapNativeModes(t, cpp, "", string(want), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+dir)
}
