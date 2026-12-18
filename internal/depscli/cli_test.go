package depscli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestRunReportsDependenciesAndRejectsMalformedFrontendOutput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell frontend fixture")
	}
	dir := t.TempDir()
	source := filepath.Join(dir, "main.pome")
	frontend := filepath.Join(dir, "frontend")
	if err := os.WriteFile(source, []byte("function result(): int32 { return 42; }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	const script = "#!/bin/sh\n" +
		"[ \"$1\" = --dependencies ] && [ \"$2\" = --source-file ] || exit 1\n" +
		"if [ \"$POME_TEST_INVALID_DEPS\" = 1 ]; then printf 'incomplete'; exit; fi\n" +
		"printf '%s\\000' \"f$3\" \"f$3\" spomeranian/console\n"
	if err := os.WriteFile(frontend, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	args := []string{"-frontend", frontend, source}
	t.Setenv("POME_TEST_INVALID_DEPS", "")
	var out bytes.Buffer
	if err := Run(context.Background(), args, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	var report sourcecompiler.DependencyReport
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Version != 1 || !slices.Equal(report.Sources, []string{source}) ||
		!slices.Equal(report.StandardModules, []string{"pomeranian/console"}) || report.NativeHeaders == nil {
		t.Fatalf("unexpected dependency report: %+v", report)
	}

	t.Setenv("POME_TEST_INVALID_DEPS", "1")
	out.Reset()
	if err := Run(context.Background(), args, &out, io.Discard); err == nil ||
		!strings.Contains(err.Error(), "invalid frontend dependency record") || out.Len() != 0 {
		t.Fatalf("malformed frontend output: %v, %q", err, out.String())
	}
}
