package cppfrontendtest

import (
	"flag"
	"fmt"
	"os"
	"sync"
	"testing"

	"github.com/puffball1567/pomeranian/testsupport/koichirotest"
)

var frontendBuildDir string
var koichiroSummary string
var frontendBuildMu sync.Mutex
var frontendBuilds = map[string]string{}

// Gate the entire package, including sanitizer positive controls, before any
// test can compile or execute C++. No checker failure is converted to a skip.
func TestMain(m *testing.M) {
	flag.Parse()
	// Go's list mode returns the inventory without executing test functions.
	if flag.Lookup("test.list").Value.String() != "" {
		os.Exit(m.Run())
	}
	status := runFrontendTests(m.Run)
	reportNativeTestTimings(os.Stderr)
	os.Exit(status)
}

func runFrontendTests(run func() int) int {
	if err := configureNativeTestJobs(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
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
