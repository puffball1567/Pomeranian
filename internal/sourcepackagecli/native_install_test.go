//go:build linux

package sourcepackagecli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcepackages"
)

func TestNativeInstallRoundTrip(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git required")
	}
	ctx := context.Background()
	root := t.TempDir()
	project := filepath.Join(root, "pomec.json")
	write := func(path, text string) {
		t.Helper()
		path = filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(action string, args ...string) (string, error) {
		t.Helper()
		var buf bytes.Buffer
		err := Run(ctx, action, append([]string{"-project", project}, args...), &buf, &buf)
		return buf.String(), err
	}
	lock := func() string {
		t.Helper()
		data, err := os.ReadFile(sourcepackages.LockPath(project))
		if err != nil || !json.Valid(data) {
			t.Fatal(err)
		}
		return string(data)
	}
	check := func(want string) {
		t.Helper()
		err := sourcepackages.CheckNative(project, "linux-x86_64")
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Fatalf("expected %q, got %v", want, err)
		}
	}
	write("pomec.json", `{"version":1}`)
	write("repo/index.pome", "function answer(): int64 { return 42; }")
	write("repo/CMakeLists.txt", "set(CMAKE_CXX_COMPILER ${CXX})\nset(CMAKE_CXX_STANDARD 20)\n")
	write("repo/build.sh", "touch "+filepath.Join(root, "executed")+"\n")
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-qm", "initial"}, {"tag", "v1.0.0"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = filepath.Join(root, "repo")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v", out, err)
		}
	}
	if out, err := run("install", "--dry-run", "demo", "./repo", "1.0.0"); err != nil || !strings.Contains(out, "(new) -> 1.0.0") {
		t.Fatal(out, err)
	}
	for _, name := range []string{".pomec", "pomec.lock.json"} {
		if _, err := os.Lstat(filepath.Join(root, name)); !os.IsNotExist(err) {
			t.Fatal("preview created", name, err)
		}
	}
	if _, err := run("install", "--require-hosted", "demo", "./repo", "1.0.0"); err == nil || !strings.Contains(err.Error(), "unresolved compiler") {
		t.Fatal(err)
	}
	if _, err := os.Lstat(sourcepackages.LockPath(project)); !os.IsNotExist(err) {
		t.Fatal("unexpected lock", err)
	}
	if out, err := run("install", "demo", "./repo", "1.0.0"); err != nil || !strings.Contains(out, "native.compatibility") {
		t.Fatal(out, err)
	}
	if _, err := os.Stat(filepath.Join(root, "executed")); !os.IsNotExist(err) {
		t.Fatal("script ran", err)
	}
	if !strings.Contains(lock(), "CMakeLists.txt") || !strings.Contains(lock(), "missing") {
		t.Fatal(lock())
	}
	check("unresolved compiler")
	out, err := run("outdated", "--all", "--json")
	var rows []sourcepackages.VersionStatus
	if err != nil || json.Unmarshal([]byte(out), &rows) != nil || len(rows) != 1 || rows[0].Name != "demo" || rows[0].Action != "current" {
		t.Fatal(out, err)
	}
	write("pomec.json", `{"version":1,"native":{"compatibility":{"demo":{"compiler":"clang","libc":"glibc"},"vcpkg:codec":{"compiler":"clang"}}}}`)
	check("pomec install")
	if out, err := run("install"); err != nil {
		t.Fatal(out, err)
	}
	var resolved struct {
		Packages map[string]struct {
			Native struct {
				Compiler, Libc, Standard string
				Missing                  []string
			}
		}
	}
	if err := json.Unmarshal([]byte(lock()), &resolved); err != nil {
		t.Fatal(err)
	}
	got := resolved.Packages["demo"].Native
	if len(got.Missing) > 0 || got.Libc != "glibc" || got.Compiler != "clang" || got.Standard != "c++20" {
		t.Fatal(lock())
	}
	check("")
	write("vcpkg.json", `{"dependencies":["codec"]}`)
	write("vcpkg", "#!/bin/sh\ntest \"$1\" = install\n")
	if err := os.Chmod(filepath.Join(root, "vcpkg"), 0755); err != nil {
		t.Fatal(err)
	}
	const port = "vcpkg_installed/x64-linux/share/codec/"
	const status = "vcpkg_installed/vcpkg/status"
	const initial = "Package: codec\nVersion: 1.2.3\nPort-Version: 2\nArchitecture: x64-linux\nStatus: install ok installed\n\nPackage: codec\nVersion: 9.0.0\nArchitecture: x64-windows\nStatus: install ok installed\n"
	write(status, initial)
	write(port+"Makefile", "CXX=c++\nCXXFLAGS += -std=c++17\n")
	write(port+"vcpkg_abi_info.txt", "compilerhash xyz")
	vcpkg := []string{"-source", "vcpkg", "-vcpkg-root", root, "-triplet", "x64-linux"}
	if out, err := run("install", vcpkg...); err != nil {
		t.Fatal(out, err)
	}
	before := lock()
	for _, s := range []string{"demo", "codec", "c++17", "c++20", "abiInfoSha256", "1.2.3#2"} {
		if !strings.Contains(before, s) {
			t.Fatal(lock())
		}
	}
	check("")
	write(status, strings.Replace(initial, "1.2.3", "1.3.0", 1))
	check("vcpkg compatibility changed")
	write(status, initial)
	write(port+"vcpkg_abi_info.txt", "compilerhash changed")
	check("vcpkg compatibility changed")
	write(port+"Makefile", "CXX=g++\n")
	if _, err := run("install", vcpkg...); err == nil || lock() != before {
		t.Fatal("conflict must preserve lock", err)
	}
	write(port+"Makefile", "CXX=clang++\n")
	if out, err := run("install", vcpkg...); err != nil {
		t.Fatal(out, err)
	}
	check("")
	if out, err := run("uninstall", "demo"); err != nil || strings.Contains(lock(), "demo") || !strings.Contains(lock(), "codec") {
		t.Fatal(out, err, lock())
	}
	if err := os.RemoveAll(filepath.Join(root, port)); err != nil {
		t.Fatal(err)
	}
	if out, err := run("install", vcpkg...); err != nil || strings.Contains(lock(), "codec") {
		t.Fatal(out, err, lock())
	}
}
