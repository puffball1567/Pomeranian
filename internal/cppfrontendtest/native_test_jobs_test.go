package cppfrontendtest

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync"
	"testing"
)

var nativeTestModeSlots = make(chan struct{}, 1)

func configureNativeTestJobs() error {
	setting := os.Getenv("KIR_NATIVE_TEST_JOBS")
	if setting == "" {
		return nil
	}
	jobs, err := strconv.Atoi(setting)
	if err != nil || jobs < 1 {
		return fmt.Errorf("KIR_NATIVE_TEST_JOBS must be a positive integer, got %q", setting)
	}
	nativeTestModeSlots = make(chan struct{}, min(jobs, runtime.GOMAXPROCS(0)))
	return nil
}

func runNativeTestModes(t *testing.T, modes []string, run func(*testing.T, string)) {
	t.Helper()
	if cap(nativeTestModeSlots) == 1 {
		for _, mode := range modes {
			t.Run(mode, func(t *testing.T) { run(t, mode) })
		}
		return
	}

	// Concurrent calls to Run keep the existing subtest names and filters.
	// Wait for every mode before the caller can reuse or clean up its fixtures.
	var done sync.WaitGroup
	for _, mode := range modes {
		nativeTestModeSlots <- struct{}{}
		done.Add(1)
		go func() {
			defer done.Done()
			defer func() { <-nativeTestModeSlots }()
			t.Run(mode, func(t *testing.T) { run(t, mode) })
		}()
	}
	done.Wait()
}
