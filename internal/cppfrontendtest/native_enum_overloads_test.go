package cppfrontendtest

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendNativeEnumOverloads(t *testing.T) {
	dir := filepath.Join("testdata", "native_enum_overloads")
	source := automaticEnumSource(t, dir)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	mode := "enum_overload_origin::v2::Protocol::Mode"
	for _, signature := range []string{
		mode + " (*)(" + mode + ") noexcept",
		mode + " (*)(const " + mode + "&) noexcept",
		"std::uint16_t (*)(std::uint16_t) noexcept",
	} {
		if !strings.Contains(string(cpp), signature) {
			t.Fatalf("generated C++ is missing %s", signature)
		}
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(dir, "reference.cpp"))
	if want != "513\n2051\n1027\n78\n" {
		t.Fatalf("reference output: %q", want)
	}
	checkMapNativeModes(t, cpp, "", want, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+dir)
}
