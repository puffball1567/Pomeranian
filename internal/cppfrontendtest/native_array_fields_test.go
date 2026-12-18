package cppfrontendtest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendNativeArrayFields(t *testing.T) {
	checkLifetimeMatrix(t, "native_array_fields")
}

func TestCPPFrontendNativeArrayFieldBounds(t *testing.T) {
	_, module := loadDecisionFixture(t, "native_array_fields")
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	// The two receiver types share a field name and first extent. Each has
	// a mutable and a read-only accessor. Check every overload independently.
	guard := []byte("if (slot < 2) { return parent.samples[slot]; }")
	if n := bytes.Count(cpp, guard); n != 4 {
		t.Fatalf("expected four checked overloads, got %d", n)
	}
	// This negative control only goes to Koichiro. It is never compiled or run.
	bad := bytes.ReplaceAll(cpp, guard, bytes.Replace(guard, []byte("< 2"), []byte("<= 2"), 1))
	path := filepath.Join(t.TempDir(), "field-bound.cpp")
	if err := koichirogate.WriteImplementation(path, bad); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, os.Getenv("KIR_KOICHIRO"), "--format=json", path, "--", "-std=c++20").Output()
	var exit *exec.ExitError
	var report koichirogate.Report
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || json.Unmarshal(out, &report) != nil ||
		report.Version != 1 || report.Tool != "koichiro" {
		t.Fatalf("expected rejected bounds control: %v\n%s", err, out)
	}
	lines := map[int]bool{}
	for _, finding := range report.Findings {
		if finding.Code == "INAPPROPRIATE_BOUND" && finding.Severity == "error" && finding.File == path {
			lines[finding.Line] = true
		}
	}
	if len(lines) != 4 {
		t.Fatalf("expected Koichiro to reject every widened guard: %+v", report.Findings)
	}
}
