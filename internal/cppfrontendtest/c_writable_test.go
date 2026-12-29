package cppfrontendtest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendCWritableBuffers(t *testing.T) {
	dir, err := filepath.Abs("testdata/c_projections")
	if err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	source := cImportOptions(t, dir, filepath.Join(work, "program")).Source
	source.Emit, source.Executable = "cpp", true
	generated, err := sourcecompiler.Generate(context.Background(), source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"::fill_bytes(", "::update_words(", "::fill_rows(",
		"(std::vector<std::uint8_t>& p0", "(std::array<std::uint16_t, 2>& p0",
	} {
		if !strings.Contains(string(generated), want) {
			t.Errorf("missing mutable buffer adapter %q", want)
		}
	}

	source.SourceFile = filepath.Join(work, "invalid.pome")
	for _, tt := range []struct{ declaration, argument, want string }{
		{"const dst: Array<uint8_t> = [];", "dst", "requires mutable array storage"},
		{"", "[uint8_t(1)]", "requires an array variable"},
	} {
		input := `import c { fill_bytes } from "projections";
function result(): int64_t { ` + tt.declaration + `
  return int64_t(fill_bytes(` + tt.argument + `, uint8_t(9)));
}`
		if err := os.WriteFile(source.SourceFile, []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := sourcecompiler.Generate(context.Background(), source, nil); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("expected %q, got %v", tt.want, err)
		}
	}
}
