//go:build linux

package sourcepackagecli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVcpkgStandaloneLifecycle(t *testing.T) {
	dir := t.TempDir()
	manifest, log := filepath.Join(dir, "vcpkg.json"), filepath.Join(dir, "calls")
	root := filepath.Join(dir, "tool")
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	const fake = `#!/bin/sh
set -eu
printf '%s\n' "$*" >> calls
case "$1" in
  x-update-baseline)
    case "$2" in
      --dry-run) echo baseline-preview ;;
      --add-initial-baseline) printf '%s\n' '{"builtin-baseline":"old"}' > vcpkg.json ;;
      *) printf '%s\n' '{"builtin-baseline":"new","dependencies":["sqlite3"],"description":"keep this"}' > vcpkg.json ;;
    esac ;;
  add)
    test "$2" = port
    test "$3" = sqlite3
    printf '%s\n' '{"builtin-baseline":"old","dependencies":["sqlite3"],"description":"keep this"}' > vcpkg.json ;;
  install) test "${FAIL_INSTALL:-0}" = 0 ;;
  *) exit 2 ;;
esac
`
	if err := os.WriteFile(filepath.Join(root, "vcpkg"), []byte(fake), 0755); err != nil {
		t.Fatal(err)
	}
	run := func(action string, args ...string) (string, error) {
		t.Helper()
		flags := []string{"-vcpkg-manifest", manifest, "-vcpkg-root", root, "-triplet", "x64-linux"}
		var output bytes.Buffer
		err := Run(context.Background(), action, append(flags, args...), &output, &output)
		return output.String(), err
	}
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if output, err := run("install", "vcpkg:sqlite3"); err != nil {
		t.Fatalf("install: %s %v", output, err)
	}
	before := read(manifest)
	if !strings.Contains(before, "sqlite3") {
		t.Fatal(before)
	}
	if output, err := run("install", "-source", "vcpkg"); err != nil || read(manifest) != before {
		t.Fatalf("restore: %s %v", output, err)
	}
	if output, err := run("update", "-source", "vcpkg", "-dry-run"); err != nil || !strings.Contains(output, "baseline-preview") || read(manifest) != before {
		t.Fatalf("update preview: %s %v", output, err)
	}
	t.Setenv("FAIL_INSTALL", "1")
	if output, err := run("update", "-source", "vcpkg"); err == nil || read(manifest) != before {
		t.Fatalf("failed update: %s %v", output, err)
	}
	t.Setenv("FAIL_INSTALL", "0")
	if output, err := run("update", "-source", "vcpkg"); err != nil || !strings.Contains(read(manifest), `"new"`) {
		t.Fatalf("update: %s %v", output, err)
	}
	if out, err := run("outdated", "-source", "vcpkg"); err != nil || !strings.Contains(out, "baseline-preview") {
		t.Fatal(out, err)
	}
	if _, err := run("update", "-source", "vcpkg", "--require-hosted"); err == nil {
		t.Fatal("unexpected hosted guard on vcpkg")
	}
	if output, err := run("upgrade", "-source", "vcpkg", "--dry-run"); err != nil || !strings.Contains(output, "baseline-preview") {
		t.Fatal(output, err)
	}
	if output, err := run("upgrade", "-source", "vcpkg"); err != nil {
		t.Fatal(output, err)
	}
	if _, err := run("upgrade", "vcpkg:sqlite3"); err == nil {
		t.Fatal("single port baseline upgrade accepted")
	}
	if output, err := run("uninstall", "vcpkg:sqlite3"); err != nil {
		t.Fatalf("uninstall: %s %v", output, err)
	}
	if after := read(manifest); strings.Contains(after, "sqlite3") || !strings.Contains(after, "keep this") {
		t.Fatal(after)
	}
	want := []string{
		"x-update-baseline --add-initial-baseline", "add port sqlite3", "install --x-manifest-root=",
		"install --x-manifest-root=", "x-update-baseline --dry-run", "x-update-baseline --x-manifest-root=",
		"install --x-manifest-root=", "x-update-baseline --x-manifest-root=", "install --x-manifest-root=",
		"x-update-baseline --dry-run", "x-update-baseline --dry-run", "x-update-baseline --x-manifest-root=", "install --x-manifest-root=", "install --x-manifest-root=",
	}
	lines := strings.Split(strings.TrimSpace(read(log)), "\n")
	if len(lines) != len(want) {
		t.Fatalf("vcpkg calls: %q", lines)
	}
	for i, prefix := range want {
		if !strings.HasPrefix(lines[i], prefix) || (strings.HasPrefix(prefix, "install ") && !strings.HasSuffix(lines[i], "--triplet=x64-linux")) {
			t.Errorf("call %d: %q, want %q", i, lines[i], prefix)
		}
	}
	for _, name := range []string{"pomec.json", "pomec.lock.json", ".pomec"} {
		if _, err := os.Lstat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("standalone command created %s", name)
		}
	}
}
