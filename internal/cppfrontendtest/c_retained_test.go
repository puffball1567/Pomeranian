package cppfrontendtest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendRetainedCQueue(t *testing.T) {
	dir, err := filepath.Abs("testdata/c_retained")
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
	for _, want := range []string{"call_subscribe(", "call_nextEvent(", "call_unsubscribe(", "call_open_view("} {
		if !strings.Contains(string(generated), want) {
			t.Errorf("missing C adapter call %s", want)
		}
	}

	source.SourceFile = filepath.Join(work, "invalid.pome")
	const invalid = `import c {open_source, close_source, open_view} from "events";
function result(): int64_t {
  let source = open_source();
  const child = open_view(source);
  close_source(source);
  return 0;
}`
	if err := os.WriteFile(source.SourceFile, []byte(invalid), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := sourcecompiler.Generate(context.Background(), source, nil); err == nil || !strings.Contains(err.Error(), "while dependent handle") {
		t.Fatalf("expected a parent lifetime error, got %v", err)
	}
}
