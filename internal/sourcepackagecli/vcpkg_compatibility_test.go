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

func TestVcpkgCompatibility(t *testing.T) {
	root := t.TempDir()
	write := func(path, data string) {
		t.Helper()
		name := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(data), 0700); err != nil {
			t.Fatal(err)
		}
	}
	write("vcpkg", "#!/bin/sh\ntest \"$1\" = install\n")
	write("vcpkg.json", `{"dependencies":["example"]}`)
	const path = "vcpkg_installed/x64-linux/share/example/pomec.compat.json"
	write(path, `{"version":1,"targets":{"linux-x86_64":{"compiler":"gcc"},"windows-x86_64":{"compiler":"msvc"}}}`)
	write("vcpkg_installed/x64-windows/share/example/pomec.compat.json", `{}`)
	args := []string{"-source", "vcpkg", "-vcpkg-root", root, "-vcpkg-manifest", filepath.Join(root, "vcpkg.json"), "-triplet", "x64-linux"}
	run := func() (string, error) {
		var out bytes.Buffer
		err := Run(context.Background(), "install", args, &out, &out)
		return out.String(), err
	}
	if out, err := run(); err != nil || !strings.Contains(out, "gcc") || strings.Contains(out, "msvc") {
		t.Fatal(out, err)
	}
	write(path, `{"version":1,"build":{"compiler":"g++","compilerVersion":"14"}}`)
	write("vcpkg_installed/x64-linux/share/example/compile_commands.json", `[{"file":"src/lib.cpp","directory":".","command":"g++-14 -std=c++20 -DSECRET=private"}]`)
	if out, err := run(); err != nil || !strings.Contains(out, "gcc") || !strings.Contains(out, "c++20") || strings.Contains(out, "SECRET") {
		t.Fatal(out, err)
	}
	write(path, `{"version":1,"targets":{"linux-x86_64":{"run":"unexpected"}}}`)
	if _, err := run(); err == nil || !strings.Contains(err.Error(), "pomec.compat.json") {
		t.Fatal(err)
	}
}
