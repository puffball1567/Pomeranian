package bootstrap

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestPlainProgressRecordsMilestones(t *testing.T) {
	var log bytes.Buffer
	progress := newBuildProgress(&log)
	progress.activity("Koichiro", "Analyze sources")(nil)
	progress.compiled(1, 30)
	progress.compiled(25, 30)
	progress.compiled(30, 30)
	progress.activity("Koichiro", "Validate report")(errors.New("rejected"))
	want := "[Koichiro] Analyze sources\n" +
		"[Koichiro] Analyze sources DONE\n" +
		"[C++] 25/30 translation units compiled\n" +
		"[C++] 30/30 translation units compiled DONE\n" +
		"[Koichiro] Validate report\n" +
		"[Koichiro] Validate report FAILED\n"
	if log.String() != want {
		t.Fatalf("plain progress: %q, want %q", log.String(), want)
	}
}

func TestTerminalProgressUpdatesActiveLine(t *testing.T) {
	var log bytes.Buffer
	progress := buildProgress{log: &log, live: true}
	progress.activity("Koichiro", "Analyze sources")(nil)
	progress.compiled(1, 2)
	progress.compiled(2, 2)
	for _, entry := range []string{
		"\r\x1b[2K[Koichiro] | Analyze sources",
		"\r\x1b[2K[Koichiro] Analyze sources DONE\n",
		"\r\x1b[2K[C++] 1/2 translation units compiled",
		"\r\x1b[2K[C++] 2/2 translation units compiled DONE\n",
	} {
		if !strings.Contains(log.String(), entry) {
			t.Fatalf("terminal progress is missing %q in %q", entry, log.String())
		}
	}
}
