package toolchain

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestInstallerScriptUsesTheSelectedRelease(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell installer")
	}
	script, err := os.ReadFile("../../scripts/install.sh")
	if err != nil {
		t.Fatal(err)
	}
	root, bin := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "scripts"), 0700); err != nil {
		t.Fatal(err)
	}
	installer := filepath.Join(root, "scripts", "install.sh")
	write(t, installer, script)
	write(t, filepath.Join(bin, "go"), []byte("#!/bin/sh\nprintf '%s\\n' \"$@\"\n"))
	write(t, filepath.Join(bin, "clang++"), []byte("#!/bin/sh\nexit 1\n"))
	write(t, filepath.Join(bin, "git"), []byte("#!/bin/sh\n[ \"$3\" = describe ] && [ -n \"$POME_INSTALL_TEST_TAG\" ] || exit 1\nprintf '%s\\n' \"$POME_INSTALL_TEST_TAG\"\n"))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("POMEC_BIN", bin)

	for _, tc := range []struct {
		name, tag  string
		stdin      bool
		args, want []string
	}{
		{
			name: "a tagged checkout", tag: "v8.9.10", args: []string{"--jobs", "2"},
			want: []string{"run", "-buildvcs=false", "./tools/pomec", "self", "install", "--source", root, "--version", "v8.9.10", "--jobs", "2"},
		},
		{
			name: "a checkout with an explicit version", args: []string{"--version", "v8.9.11"},
			want: []string{"run", "-buildvcs=false", "./tools/pomec", "self", "install", "--source", root, "--version", "v8.9.11"},
		},
		{
			name: "the published installer", stdin: true, args: []string{"--jobs", "3"},
			want: []string{"run", "github.com/puffball1567/pomeranian/tools/pomec@latest", "self", "install", "--jobs", "3"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("POME_INSTALL_TEST_TAG", tc.tag)
			args := append([]string{installer}, tc.args...)
			if tc.stdin {
				args = append([]string{"-s", "--"}, tc.args...)
			}
			cmd := exec.Command("sh", args...)
			if tc.stdin {
				cmd.Stdin = bytes.NewReader(script)
			}
			out, err := cmd.CombinedOutput()
			if got := strings.Split(strings.TrimSpace(string(out)), "\n"); err != nil || !slices.Equal(got, tc.want) {
				t.Fatalf("installer arguments: %q, %v, want %q", got, err, tc.want)
			}
		})
	}
}
