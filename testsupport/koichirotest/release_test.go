package koichirotest

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestConfigure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX executable fixtures")
	}
	const key = "KIR_KOICHIRO"
	t.Setenv(key, "")
	unset := func() {
		t.Helper()
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	root := t.TempDir()
	unset()
	if err := Configure(root); err != nil {
		t.Fatal(err)
	}
	if _, ok := os.LookupEnv(key); ok {
		t.Fatal("missing installation must not imply a checker")
	}
	path := filepath.Join(root, "build", "koichiro-v"+Version, "koichiro")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	writeVersion := func(v string) {
		t.Helper()
		if err := os.WriteFile(path, []byte("#!/bin/sh\necho 'koichiro "+v+" (clang)'\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, v := range []string{"0.4.2", Version + "0"} {
		writeVersion(v)
		if err := Configure(root); err == nil || !strings.Contains(err.Error(), "expected koichiro "+Version) {
			t.Fatal("accepted a different version", v, err)
		}
	}
	for _, value := range []string{"", "checker-for-comparison"} {
		t.Setenv(key, value)
		if err := Configure(root); err != nil {
			t.Fatal(err)
		}
		if got, ok := os.LookupEnv(key); !ok || got != value {
			t.Fatal("overrode explicit checker selection")
		}
	}
	unset()
	writeVersion(Version)
	if err := Configure(root); err != nil || os.Getenv(key) != path {
		t.Fatal("failed to select the development release", err)
	}
}
