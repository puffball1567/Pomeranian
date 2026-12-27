package sourcecompiler

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestFrontendOutputBudget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX tool fixture")
	}
	const mib = 1 << 20
	for _, tc := range []struct {
		name                 string
		size, limit          int
		redirect, diagnostic string
	}{
		{"at limit", mib, 1, "", ""},
		{"over limit", mib + 1, 1, "", "frontend KIR output exceeds 1 MiB"},
		{"raised limit", mib + 1, 2, "", ""},
		{"large stderr", SourceLimit + 1, 2, " >&2", "frontend diagnostic output exceeds"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tool := filepath.Join(t.TempDir(), "frontend")
			command := fmt.Sprintf("#!/bin/sh\nexec head -c %d /dev/zero%s\n", tc.size, tc.redirect)
			if err := os.WriteFile(tool, []byte(command), 0700); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			got, err := runFrontend(ctx, Options{Frontend: tool, MaxKIRMiB: tc.limit}, strings.NewReader(""), nil, nil)
			if tc.diagnostic != "" {
				if got != nil || err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
					t.Fatalf("got %d bytes, error %v. Expected %q", len(got), err, tc.diagnostic)
				}
			} else if err != nil || len(got) != tc.size {
				t.Fatalf("got %d bytes, error %v. Expected %d bytes", len(got), err, tc.size)
			}
		})
	}
}
