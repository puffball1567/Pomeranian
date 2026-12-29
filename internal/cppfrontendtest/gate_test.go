package cppfrontendtest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCPPFrontendGateFailures(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const control = `{"version":1,"tool":"koichiro","findings":[{"code":"DOUBLE_FREE","severity":"error"},{"code":"UNVALIDATED_INDEX","severity":"error"},{"code":"USE_OF_UNINITIALIZED","severity":"error"}]}`
	for _, tc := range []struct{ name, script string }{
		{"missing", ""},
		{"invalid json", "echo broken; exit 1"},
		{"control not detected", `echo '{"version":1,"tool":"koichiro","findings":[]}'; exit 0`},
		{"bounds control not detected", `echo '{"version":1,"tool":"koichiro","findings":[{"code":"DOUBLE_FREE","severity":"error"},{"code":"USE_OF_UNINITIALIZED","severity":"error"}]}'; exit 1`},
		{"initialisation control not detected", `echo '{"version":1,"tool":"koichiro","findings":[{"code":"DOUBLE_FREE","severity":"error"},{"code":"UNVALIDATED_INDEX","severity":"error"}]}'; exit 1`},
		{"implementation error", "echo '{\"version\":1,\"tool\":\"koichiro\",\"findings\":[{\"code\":\"TEST_ERROR\",\"severity\":\"error\"}]}'; exit 1"},
		{"malformed clean report", "echo '{}'; exit 0"},
		{"unsafe override", `echo '{"version":1,"tool":"koichiro","findings":[],"coverage":{"unsafeVouches":[{}]}}'; exit 0`},
		{"nonzero clean report", `echo '{"version":1,"tool":"koichiro","findings":[]}'; exit 2`},
		{"partial ownership scope", `echo '{"version":1,"tool":"koichiro","findings":[],"scope":[{"file":"../../frontend/cpp/array_find.cpp","functions":2,"axes":{"ownership":{"mode":"functions","checked":1,"unchecked":["second"]}}}]}'; exit 0`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			checker := ""
			if tc.script != "" {
				checker = filepath.Join(dir, "checker")
				script := "#!/bin/sh\n"
				if tc.name != "invalid json" && !strings.Contains(tc.name, "control not detected") {
					script += "case \"$2\" in */positive.cpp) echo '" + control + "'; exit 1;; esac\n"
				}
				script += tc.script + "\n"
				if err := os.WriteFile(checker, []byte(script), 0700); err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, self, "-test.run=^TestCPPFrontendKoichiro$", "-test.v")
			cmd.Env = append(os.Environ(), "KIR_KOICHIRO="+checker, "TMPDIR="+dir)
			out, err := cmd.CombinedOutput()
			if err == nil || !strings.Contains(string(out), "C++ pre-compilation gate:") || strings.Contains(string(out), "=== RUN") {
				t.Fatalf("test execution was not blocked: %v\n%s", err, out)
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range entries {
				if entry.IsDir() {
					t.Errorf("failed gate left temporary directory: %s", entry.Name())
				}
			}
		})
	}
}

func TestCPPFrontendBuildReuse(t *testing.T) {
	first := buildFrontend(t)
	if second := buildFrontend(t); first != second {
		t.Fatal("identical compiler configuration was rebuilt")
	}
	expected := frontendBuildDir
	if bundle := os.Getenv("KIR_CPP_FRONTEND_SNAPSHOT_BUNDLE"); bundle != "" {
		expected = filepath.Join(bundle, "plain")
	} else if snapshot := os.Getenv("KIR_CPP_FRONTEND_SNAPSHOT"); snapshot != "" {
		expected = filepath.Clean(snapshot)
	}
	if filepath.Dir(first) != expected {
		t.Fatalf("frontend binary %q must belong to %q", first, expected)
	}
}
