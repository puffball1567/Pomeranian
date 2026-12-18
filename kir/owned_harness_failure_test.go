package kir

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/testsupport/nativefailstoptest"
)

func TestOwnedHarnessAllocationLimitExitsNormally(t *testing.T) {
	code, err := EmitCPP(ownedScenarioModule())
	if err != nil {
		t.Fatal(err)
	}
	harness := "#define KIR_TEST_MAX_LIVE_ALLOCATIONS 0\n" + ownedCPPHarness()
	code = append(code, harness...)
	binary := buildStandaloneCPP(t, code, "c++", nil)
	cmd := exec.Command(binary)
	cmd.Stdin = strings.NewReader(string(TypeU64) + " 1 2 0\n")
	out, err := cmd.CombinedOutput()
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 87 || nativefailstoptest.Stopped(err) ||
		!bytes.Contains(out, []byte("test live-allocation limit exceeded")) {
		t.Fatalf("allocation limit must fail normally, not satisfy a generated guard: %v %s", err, out)
	}
}
