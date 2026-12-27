package cppfrontendtest

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendCFixedArrayDeclarators(t *testing.T) {
	dir, err := filepath.Abs("testdata/c_fixed_array_declarators")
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
	for _, fragment := range []string{
		"const std::array<std::array<std::int32_t, 3>, 2>& p0",
		// Direct rows lend the caller's storage.
		"const int (*const p0_rows)[3] = reinterpret_cast<const int (*)[3]>(p0.data());",
		// The copy adapter selected for adjusted_rows builds temporary C rows.
		"const int p0_rows[2][3] = {",
		"static_cast<int>(p0[1][2])",
		"::explicit_rows(p0_rows)",
		"::adjusted_rows(p0_rows)",
		"::typedef_rows(static_cast<unsigned char>(2), p0_rows)",
		"::ordinary_values(p0)",
	} {
		if !strings.Contains(code, fragment) {
			t.Errorf("missing C array projection %q", fragment)
		}
	}
}
