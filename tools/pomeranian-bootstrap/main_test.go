package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBootstrapCLI(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	dir := t.TempDir()
	bin := filepath.Join(dir, "pomeranian-bootstrap")
	if output, err := exec.CommandContext(ctx, "go", "build", "-buildvcs=false", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build tool: %v\n%s", err, output)
	}
	if output, err := exec.CommandContext(ctx, bin, "-help").CombinedOutput(); err != nil ||
		!strings.Contains(string(output), "-jobs") {
		t.Fatalf("help: %v, %q", err, output)
	}
	bundle := filepath.Join(dir, "bundle")
	for _, tc := range []struct {
		flag, value, diagnostic string
	}{
		{"-jobs", "0", "invalid deadline or job count"},
		{"-timeout", "0", "invalid deadline or job count"},
		{"-root", filepath.Join(dir, "missing root"), "repository root:"},
	} {
		cmd := exec.CommandContext(ctx, bin, "-out", bundle, tc.flag, tc.value)
		output, err := cmd.CombinedOutput()
		if err == nil || cmd.ProcessState.ExitCode() != 1 || !strings.Contains(string(output), tc.diagnostic) {
			t.Fatalf("%s: %v, %q", tc.flag, err, output)
		}
		if _, err := os.Stat(bundle); !os.IsNotExist(err) {
			t.Fatalf("%s published a bundle on failure: %v", tc.flag, err)
		}
	}
}
