package bootstrap

import (
	"strings"
	"testing"
	"time"
)

type progressLog chan string

func (log progressLog) Write(data []byte) (int, error) {
	select {
	case log <- string(data):
	default:
	}
	return len(data), nil
}

func TestReportActivityPrintsWhileWorkIsRunning(t *testing.T) {
	log := make(progressLog, 4)
	stop := reportActivity(log, "Checking frontend", time.Millisecond)
	defer stop()
	if got := <-log; got != "Checking frontend...\n" {
		t.Fatalf("initial progress: %q", got)
	}
	select {
	case got := <-log:
		if !strings.HasPrefix(got, "Checking frontend (") || !strings.HasSuffix(got, " elapsed)\n") {
			t.Fatalf("activity update: %q", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no progress while the phase was still running")
	}
}
