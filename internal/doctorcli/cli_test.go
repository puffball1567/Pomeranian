package doctorcli

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRunReportsSelectedTools(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("checked native toolchain requires Linux x86-64")
	}
	dir := t.TempDir()
	tool := filepath.Join(dir, "test tool")
	script := "#!/bin/sh\n[ \"$1\" = --version ] || exit 1\nprintf 'probe 1.2\\nother output\\n'\n"
	if err := os.WriteFile(tool, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	args := []string{"-frontend", tool, "-koichiro", tool, "-cxx", tool, "-I", dir}
	var output bytes.Buffer
	if err := Run(context.Background(), args, &output, io.Discard); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"frontend", "Koichiro", "C++"} {
		if !strings.Contains(output.String(), label+": probe 1.2 ("+tool+")\n") {
			t.Fatalf("%s version missing from %q", label, output.String())
		}
	}
	if strings.Contains(output.String(), "other output") {
		t.Fatalf("extra version output included: %q", output.String())
	}

	args[5] = filepath.Join(dir, "missing compiler")
	args[7] = filepath.Join(dir, "missing includes")
	output.Reset()
	err := Run(context.Background(), args, &output, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "C++ (-cxx)") ||
		!strings.Contains(err.Error(), "native search directory is unavailable") {
		t.Fatalf("missing-tool and include diagnostics: %v", err)
	}
	if !strings.Contains(output.String(), "Koichiro: probe 1.2") {
		t.Fatalf("available tool omitted: %q", output.String())
	}
}
