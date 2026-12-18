package cppfrontendtest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendFreestandingNativeStructArrays(t *testing.T) {
	source := sourcecompiler.Options{
		Frontend: buildFrontend(t), Koichiro: os.Getenv("KIR_KOICHIRO"), Emit: "cpp", Freestanding: true,
		SourceFile:                   filepath.Join("testdata", "freestanding_native_struct_array", "main.pome"),
		FreestandingMaxArrayElements: 4, FreestandingMaxRecordFields: 12,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	checkFreestandingNativeStructObjects(t, ctx, source, "source_fn_2", "", "70\n")
	checked, err := sourcecompiler.Generate(ctx, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingArrayBound(t, ctx, source.Koichiro, checked)
	for _, limits := range [][2]uint64{{0, 12}, {3, 12}, {4, 0}, {4, 11}} {
		bounded := source
		bounded.FreestandingMaxArrayElements, bounded.FreestandingMaxRecordFields = limits[0], limits[1]
		out, err := sourcecompiler.Generate(ctx, bounded, nil)
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "bounded value signature") {
			t.Fatalf("native arrays accepted with caps %v: %v", limits, err)
		}
	}
}

func checkFreestandingArrayBound(t *testing.T, ctx context.Context, checker string, checked []byte) {
	t.Helper()
	guard := []byte("if (slot < length) { return buffer[slot]; }")
	if bytes.Count(checked, guard) != 1 {
		t.Fatal("expected a single freestanding checked array accessor")
	}
	bad := bytes.Replace(checked, guard, []byte("if (slot <= length) { return buffer[slot]; }"), 1)
	path := filepath.Join(t.TempDir(), "unbounded.cpp")
	if err := koichirogate.WriteImplementation(path, bad); err != nil {
		t.Fatal(err)
	}
	// Analyze the one-past-end control without compiling or executing it.
	out, err := exec.CommandContext(ctx, checker, "--format=json", path, "--", "-std=c++20", "-ffreestanding", "-fno-exceptions").Output()
	var exit *exec.ExitError
	var report koichirogate.Report
	if !errors.As(err, &exit) || exit.ExitCode() != 1 ||
		json.Unmarshal(out, &report) != nil || report.Version != 1 || report.Tool != "koichiro" {
		t.Fatalf("expected Koichiro to reject the widened guard: %v\n%s", err, out)
	}
	for _, finding := range report.Findings {
		if finding.Code == "INAPPROPRIATE_BOUND" && finding.Severity == "error" &&
			finding.File == path && strings.Contains(finding.Message, "'slot' must be < 'length'") {
			return
		}
	}
	t.Fatalf("expected an array-bound diagnostic for the checked accessor: %+v", report.Findings)
}
