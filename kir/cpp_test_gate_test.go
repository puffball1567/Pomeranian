package kir

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/testsupport/koichirotest"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if err := koichirotest.Configure(".."); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// Native emitter regressions must inspect both generated and client code
// before invoking a C++ compiler. A missing checker is not a passing test.
func checkGeneratedCPPTestKoichiro(t *testing.T, paths ...string) {
	t.Helper()
	checkGeneratedCPPTestKoichiroFlags(t, nil, paths...)
}

func checkGeneratedCPPTestKoichiroFlags(t *testing.T, flags []string, paths ...string) {
	t.Helper()
	checker := os.Getenv("KIR_KOICHIRO")
	if checker == "" {
		t.Fatal("KIR_KOICHIRO is required before generated C++ compilation")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	args := append([]string{"--format=json"}, paths...)
	args = append(args, "--", "-std=c++20")
	args = append(args, flags...)
	out, err := exec.CommandContext(ctx, checker, args...).Output()
	var report struct {
		Tool     string            `json:"tool"`
		Version  int               `json:"version"`
		Findings []json.RawMessage `json:"findings"`
		Coverage struct {
			UnsafeVouches []json.RawMessage `json:"unsafeVouches"`
		} `json:"coverage"`
	}
	if err != nil || json.Unmarshal(out, &report) != nil || report.Tool != "koichiro" || report.Version != 1 || report.Findings == nil || len(report.Findings) != 0 || len(report.Coverage.UnsafeVouches) != 0 {
		t.Fatalf("generated C++ Koichiro gate: %v %s", err, out)
	}
}
