package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/testsupport/koichirotest"
	"os"
	"sync"
	"testing"
)

var frontendBuildDir string
var koichiroSummary string
var frontendBuildMu sync.Mutex
var frontendBuilds = map[string]string{}

// Gate the entire package, including sanitizer positive controls, before any
// test can compile or execute C++. No checker failure is converted to a skip.
func TestMain(m *testing.M) {
	os.Exit(runFrontendTests(m.Run))
}

func runFrontendTests(run func() int) int {
	if err := koichirotest.Configure("../.."); err != nil {
		fmt.Fprintln(os.Stderr, "C++ pre-compilation gate:", err)
		return 1
	}
	dir, err := os.MkdirTemp("", "kir-cpp-verification-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll(dir)
	frontendBuildDir = dir
	koichiroSummary, err = verifyFrontendKoichiro(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "C++ pre-compilation gate:", err)
		return 1
	}
	fmt.Fprintln(os.Stderr, koichiroSummary)
	return run()
}
