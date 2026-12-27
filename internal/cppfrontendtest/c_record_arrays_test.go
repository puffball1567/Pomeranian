package cppfrontendtest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendCRecordArrays(t *testing.T) {
	dir, err := filepath.Abs("testdata/c_record_arrays")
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
	for _, want := range []string{".cells[1][2]", ".points[0].x", ".flags[1]", "::tile_offset()", "::tile_weight()"} {
		if !strings.Contains(string(generated), want) {
			t.Errorf("missing C adapter expression %q", want)
		}
	}
	source.SourceFile = filepath.Join(work, "invalid.pome")
	input := `import c { unspecified } from "tiles";
function result(): int64_t { return int64_t(unspecified()); }`
	if err := os.WriteFile(source.SourceFile, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := sourcecompiler.Generate(context.Background(), source, nil); err == nil || !strings.Contains(err.Error(), "no prototype") {
		t.Fatalf("expected unspecified parameters to be rejected, got %v", err)
	}
}
