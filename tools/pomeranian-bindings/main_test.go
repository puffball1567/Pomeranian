package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/buildinfo"
)

func TestBindingsCLI(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	dir := t.TempDir()
	bin := filepath.Join(dir, "pomeranian-bindings")
	if output, err := exec.CommandContext(ctx, "go", "build", "-buildvcs=false", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build tool: %v\n%s", err, output)
	}
	if output, err := exec.CommandContext(ctx, bin, "-version").CombinedOutput(); err != nil ||
		string(output) != "pomeranian-bindings "+buildinfo.Version+"\n" {
		t.Fatalf("version: %v, %q", err, output)
	}
	plan := filepath.Join(dir, "invalid.json")
	if err := os.WriteFile(plan, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, bin, "-plan", plan)
	output, err := cmd.CombinedOutput()
	if err == nil || cmd.ProcessState.ExitCode() != 1 || !strings.Contains(string(output), "EOF") {
		t.Fatalf("invalid binding plan: %v, %q", err, output)
	}
}
