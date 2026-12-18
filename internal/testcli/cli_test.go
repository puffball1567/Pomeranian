package testcli

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunSkipsUnavailableTestsAndReportsUnmatchedFilter(t *testing.T) {
	t.Setenv("POME_TEST_REQUIRED_VALUE", "")
	dir := t.TempDir()
	project := filepath.Join(dir, "pomec.json")
	config := "{\"version\":1,\"entry\":\"main.pome\",\"tests\":{\"cases\":{\"optional\":{\"entry\":\"missing.pome\",\"requiresEnv\":[\"POME_TEST_REQUIRED_VALUE\"]}}}}"
	if err := os.WriteFile(project, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	var diagnostics bytes.Buffer
	args := []string{"-project", project}
	if err := Run(context.Background(), args, io.Discard, &diagnostics); err != nil {
		t.Fatal(err)
	}
	want := "SKIP optional: requires POME_TEST_REQUIRED_VALUE\n0 test programs passed\n"
	if diagnostics.String() != want {
		t.Fatalf("test summary: %q, want %q", diagnostics.String(), want)
	}
	diagnostics.Reset()
	if err := Run(context.Background(), append(args, "--filter", "unmatched"), io.Discard, &diagnostics); err == nil ||
		!strings.Contains(err.Error(), "no tests matched --filter") || diagnostics.Len() != 0 {
		t.Fatalf("unmatched filter: %v, %q", err, diagnostics.String())
	}
}
