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

func TestCPPFrontendNativeInheritedMethods(t *testing.T) {
	dir := filepath.Join("testdata", "native_inherited_methods")
	source := automaticEnumSource(t, dir)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, spelling := range []string{
		"kir_native_owner<native_counters::Owner>", "(::vendor::v1::Counter::*)",
		"(::native_counters::Inspect::*)", "&native_counters::Owner::inspect",
		"&native_counters::Owner::read", "&::native_counters::Owner::scale",
		"static_cast<::vendor::v1::Counter&&>(std::move(p0.get())).*method",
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
	if err != nil || string(want) != "42\n51\n21\n43\n0\n1\n" {
		t.Fatalf("reference output: %q (%v)", want, err)
	}
	checkMapNativeModes(t, cpp, "", string(want), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+dir)

	t.Run("consumed-owner", func(t *testing.T) {
		source.ModuleRoot = t.TempDir()
		source.SourceFile = filepath.Join(source.ModuleRoot, "invalid.pome")
		const invalid = `import cpp { Create, Read, Take } from "counter";
function result(): int64 {
  let counter = Create(20);
  Take(counter);
  return int64(Read(counter));
}`
		if err := os.WriteFile(source.SourceFile, []byte(invalid), 0600); err != nil {
			t.Fatal(err)
		}
		out, err := sourcecompiler.GenerateChecked(ctx, source, nil)
		if len(out) != 0 || err == nil || !strings.Contains(err.Error(), "consume") {
			t.Fatalf("use after inherited consuming method: %s (%v)", out, err)
		}
	})
}
