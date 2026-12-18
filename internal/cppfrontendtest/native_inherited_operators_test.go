package cppfrontendtest

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendNativeInheritedOperators(t *testing.T) {
	dir := filepath.Join("testdata", "native_inherited_operators")
	source := automaticEnumSource(t, dir)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, spelling := range []string{
		"(::operator_provider::v2::Value::*)(std::uint64_t) & noexcept",
		"(::operator_provider::v2::Value::*)(std::uint16_t) const & noexcept",
		"(operator_example::Owner::*)(std::uint64_t) const & noexcept",
		"(::operator_provider::v2::Value::*)(std::uint64_t) && noexcept",
		"&operator_example::Owner::operator[]",
	} {
		if !strings.Contains(string(cpp), spelling) {
			t.Fatalf("generated C++ is missing %s", spelling)
		}
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(dir, "reference.cpp"))
	if want != "20\n26\n25\n205\n1\n60\n0\n1\n" {
		t.Fatalf("reference output: %q", want)
	}
	checkMapNativeModes(t, cpp, "", want, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+dir)
}
