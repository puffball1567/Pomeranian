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

func TestCPPFrontendNativeInheritedConversions(t *testing.T) {
	dir := filepath.Join("testdata", "native_inherited_conversions")
	source := automaticEnumSource(t, dir)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, spelling := range []string{
		"std::uint64_t (::provider::v1::Number::*)() const & noexcept",
		"std::uint64_t (::provider::v1::Number::*)() & noexcept",
		"std::uint16_t (::provider::v1::Number::*)() && noexcept",
		"bool (::provider::v1::Number::*)() const & noexcept",
		"std::int32_t (::native_conversions::Auxiliary::*)() const & noexcept",
		"&native_conversions::Owner::operator bool",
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
	if err != nil || string(want) != "20\n25\n25\ntrue\n-13\n1\n32\n0\n1\n" {
		t.Fatalf("reference output: %q (%v)", want, err)
	}
	checkMapNativeModes(t, cpp, "", string(want), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+dir)
}
