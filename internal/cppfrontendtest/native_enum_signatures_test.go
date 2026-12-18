package cppfrontendtest

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendNativeEnumSignatures(t *testing.T) {
	dir := filepath.Join("testdata", "native_enum_signatures")
	source := automaticEnumSource(t, dir)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, signature := range []string{
		"enum_origin::v2::Protocol::Mode (*)() noexcept",
		"enum_origin::v2::Protocol::Mode (*)(enum_origin::v2::Protocol::Mode) noexcept",
		"enum_origin::v2::Protocol::Mode (*)(const enum_origin::v2::Protocol::Mode&) noexcept",
	} {
		if !strings.Contains(string(cpp), signature) {
			t.Fatalf("generated C++ is missing %s", signature)
		}
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(dir, "reference.cpp"))
	if want != "513\n2051\n2051\n" {
		t.Fatalf("reference output: %q", want)
	}
	checkMapNativeModes(t, cpp, "", want, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+dir)
}
