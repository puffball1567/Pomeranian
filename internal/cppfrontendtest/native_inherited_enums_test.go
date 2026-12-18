package cppfrontendtest

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendNativeInheritedEnums(t *testing.T) {
	dir := filepath.Join("testdata", "native_inherited_enums")
	source := automaticEnumSource(t, dir)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cpp, err := sourcecompiler.GenerateChecked(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cpp), "enum_provider::v2::Protocol::Mode") {
		t.Fatal("generated C++ is missing the declaring enum type")
	}
	want := nativeReferenceResult(t, ctx, filepath.Join(dir, "reference.cpp"))
	if want != "3\n513\n2049\n513\n" {
		t.Fatalf("reference output: %q", want)
	}
	checkMapNativeModes(t, cpp, "", want, []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+dir)
}
