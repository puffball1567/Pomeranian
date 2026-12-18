package fmtcli

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunChecksAndWritesSource(t *testing.T) {
	input := "function result(): int32 {\nreturn 42;  \n}\n"
	want := "function result(): int32 {\n  return 42;\n}\n"
	path := filepath.Join(t.TempDir(), "sample.pome")
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	var output, diagnostics bytes.Buffer
	if err := Run(ctx, []string{path}, &output, &diagnostics); err != nil || output.String() != want {
		t.Fatalf("formatted stdout: %q, %v", output.String(), err)
	}
	if err := Run(ctx, []string{"-check", path}, io.Discard, &diagnostics); err == nil ||
		!strings.Contains(diagnostics.String(), "Needs formatting: "+path) {
		t.Fatalf("format check: %v, %q", err, diagnostics.String())
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != input {
		t.Fatalf("format check changed source: %q, %v", got, err)
	}
	if err := Run(ctx, []string{"-w", path}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != want {
		t.Fatalf("formatted file: %q, %v", got, err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("formatting changed file permissions: %v, %v", info, err)
	}
	if err := Run(ctx, []string{"-check", path}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
}
