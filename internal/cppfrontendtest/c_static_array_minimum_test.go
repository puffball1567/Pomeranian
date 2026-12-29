package cppfrontendtest

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendCStaticArrayMinimum(t *testing.T) {
	dir, err := filepath.Abs("testdata/c_static_array_minimum")
	if err != nil {
		t.Fatal(err)
	}
	source := cImportOptions(t, dir, filepath.Join(t.TempDir(), "program")).Source
	source.Emit, source.Executable = "cpp", true
	generated, err := sourcecompiler.Generate(context.Background(), source, nil)
	if err != nil {
		t.Fatal(err)
	}
	code := string(generated)
	check := strings.Index(code, "if (p0_count < 4ULL) return static_cast<std::int32_t>(-9);")
	call := strings.Index(code, "::minimum_write(")
	if check < 0 || call < 0 || check >= call {
		t.Fatal("expected a minimum-length check before calling C")
	}
}
