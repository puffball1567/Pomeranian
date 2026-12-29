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

func TestCPPFrontendNativeClassUsing(t *testing.T) {
	dir := filepath.Join("testdata", "native_class_using")
	source := automaticEnumSource(t, dir)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, spelling := range []string{
		"(::provider::v2::Counter::*)(std::uint16_t)",
		"(native_using::Owner::*)(std::uint64_t)",
		"&native_using::Owner::read", "&::native_using::Owner::status",
		"static_cast<::provider::v2::Counter&&>(std::move(p0.get())).*method",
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
	if err != nil || string(want) != "42\n7\n109\n11\n43\n0\n1\n" {
		t.Fatalf("reference output: %q (%v)", want, err)
	}
	checkMapNativeModes(t, cpp, "", string(want), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+dir)
}
