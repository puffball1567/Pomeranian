package bootstrap

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/buildinfo"
)

func TestVerifyReleaseChecker(t *testing.T) {
	const version = "0.3.5"
	for _, tc := range []struct {
		label, output string
		accepted      bool
	}{
		{"matching", "koichiro " + buildinfo.DefaultKoichiroRelease().Version + " (Clang)", true},
		{"old", "koichiro 0.4.4 (Clang)", false},
		{"malformed", "checker " + buildinfo.DefaultKoichiroRelease().Version, false},
	} {
		t.Run(tc.label, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "koichiro")
			err := os.WriteFile(path, []byte("#!/bin/sh\nprintf '%s\\n' '"+tc.output+"'\n"), 0700)
			if err != nil {
				t.Fatal(err)
			}
			err = verifyReleaseChecker(context.Background(), path, version)
			if tc.accepted {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "tools/pomec@v"+version) {
				t.Fatalf("expected an installer version diagnostic, got %v", err)
			}
		})
	}
}
