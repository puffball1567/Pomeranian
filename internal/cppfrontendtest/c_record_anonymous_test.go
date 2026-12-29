package cppfrontendtest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendCAnonymousRecords(t *testing.T) {
	dir, err := filepath.Abs("testdata/c_record_anonymous")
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
	for _, want := range []string{"status.counter", "status.marker", "status.grid[1][2]", "status.points[0].y", "status.sample"} {
		if !strings.Contains(string(generated), want) {
			t.Errorf("missing promoted member path %q", want)
		}
	}
	source.SourceFile = filepath.Join(work, "ambiguous.pome")
	const ambiguous = `import c { Ambiguous } from "packets";
function result(): int64_t { return 0; }`
	if err := os.WriteFile(source.SourceFile, []byte(ambiguous), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := sourcecompiler.Generate(context.Background(), source, nil); err == nil || !strings.Contains(err.Error(), "active-member contract") {
		t.Fatalf("expected a diagnostic for an untagged union with multiple alternatives, got %v", err)
	}
}
