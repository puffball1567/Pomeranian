package toolchain

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"github.com/puffball1567/pomeranian/internal/projectconfig"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func newTestManager(t *testing.T) manager {
	t.Helper()
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("Linux amd64 install profile")
	}
	t.Setenv("POMEC_BIN", filepath.Join(t.TempDir(), "user's bin"))
	m, err := newManager(io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	m.fetch = func(_ context.Context, url string, _ int64) ([]byte, error) {
		t.Fatalf("unexpected network access: %s", url)
		return nil, nil
	}
	return m
}

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0755); err != nil {
		t.Fatal(err)
	}
}

func hash(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func fixture(t *testing.T, v string, broken bool) string {
	t.Helper()
	dir := t.TempDir()
	tool := filepath.Join(t.TempDir(), "compiler")
	write(t, tool, []byte("compiler"))
	settings := fmt.Sprintf(`{"version":1,"tools":{"koichiro":%q,"cxx":%q}}`, tool, tool)
	write(t, filepath.Join(dir, "pomeranian-tools.json"), []byte(settings))
	for _, name := range []string{"LICENSE", "NOTICE", "THIRD_PARTY_NOTICES.md", "licenses/go/LICENSE", "docs/generated-output-permission.md"} {
		write(t, filepath.Join(dir, name), []byte("notice"))
	}
	b := bundle.Manifest{Schema: 1, Product: "Pomeranian", Version: v, Host: "linux/amd64", KoichiroSummary: "test",
		Artifacts: map[string]string{}, SourceFiles: map[string]string{"go.mod": hash(nil)}, Tools: map[string]string{"cxx": hash([]byte("compiler")), "go": hash(nil), "koichiro": hash([]byte("compiler"))}}
	code := 0
	if broken {
		code = 1
	}
	for _, name := range []string{"pomec", "pomeranian-frontend", "pomeranian-bindings"} {
		data := []byte(fmt.Sprintf("#!/bin/sh\ncase \"$1\" in version) echo 'pomec %s';; doctor) exit %d;; *) printf '%%s\\n' \"$@\";; esac\n", v, code))
		write(t, filepath.Join(dir, name), data)
		b.Artifacts[name] = hash(data)
	}
	data, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "build-manifest.json"), data)
	return dir
}

func command(t *testing.T, m manager, args ...string) string {
	t.Helper()
	var output bytes.Buffer
	if err := m.run(context.Background(), args, &output); err != nil {
		t.Fatalf("%v: %v", args, err)
	}
	return output.String()
}

func invoke(t *testing.T, m manager, args ...string) string {
	t.Helper()
	out, err := exec.Command(filepath.Join(m.bin, "pomec"), args...).CombinedOutput()
	if err != nil {
		t.Fatal(err, string(out))
	}
	return string(out)
}

func TestInstallUseAndRollback(t *testing.T) {
	m := newTestManager(t)
	for _, v := range []string{"0.3.1", "0.10.0"} {
		src := fixture(t, v, false)
		command(t, m, "self", "install", "--from", src)
		command(t, m, "self", "install", "--from", src)
		if got := invoke(t, m, "version"); got != "pomec "+v+"\n" {
			t.Fatal(got)
		}
	}
	if got := command(t, m, "versions", "list"); got != "* v0.10.0\n  v0.3.1\n" {
		t.Fatal(got)
	}
	command(t, m, "use", "--offline", "v0.3.1")
	if got := invoke(t, m, "run", "path with spaces", "--", "*", ""); got != "run\npath with spaces\n--\n*\n\n" {
		t.Fatal(got)
	}
	if got := invoke(t, m, "update", "example"); got != "update\nexample\n" {
		t.Fatal(got)
	}
	if got := invoke(t, m, "self", "update", "--check"); got != "self\nupdate\n--check\n" {
		t.Fatal(got)
	}
	for _, args := range [][]string{
		{"self", "install", "--from", fixture(t, "0.11.0", true)},
		{"use", "--offline", "v0.9.1"}, {"use", "0.1"}, {"use", "../0.3.1"}, {"use", "v0.03.1"}, {"use", "0.1.0-rc.1"}, {"use", ""},
		{"self", "install", "--from", "bad", "--version", "0.3.1"}, {"self", "update", "unknown"}, {"versions", "--bad"},
	} {
		if err := m.run(context.Background(), args, io.Discard); err == nil {
			t.Errorf("accepted %v", args)
		}
		if got := invoke(t, m, "version"); got != "pomec 0.3.1\n" {
			t.Fatal(got)
		}
	}
	if dirs, _ := filepath.Glob(filepath.Join(m.root, ".install-*")); len(dirs) > 0 {
		t.Fatal(dirs)
	}
	if dirs, _ := m.installed(); len(dirs) != 2 {
		t.Fatal(dirs)
	}
}

func TestInstallLocalToolSettingsStayEditable(t *testing.T) {
	m := newTestManager(t)
	source := fixture(t, "0.3.1", false)
	initial := []byte(`{"version":1,"tools":{}}`)
	write(t, filepath.Join(source, projectconfig.LocalToolsFilename), initial)
	command(t, m, "self", "install", "--from", source)
	local := filepath.Join(m.root, "0.3.1", projectconfig.LocalToolsFilename)
	if data, err := os.ReadFile(local); err != nil || !bytes.Equal(data, initial) {
		t.Fatalf("copied override settings: %q, %v", data, err)
	}
	updated := []byte(`{"version":1,"tools":{"koichiro":"/opt/koichiro/bin/koichiro"}}`)
	write(t, local, updated)
	command(t, m, "use", "--offline", "0.3.1")
	if data, err := os.ReadFile(local); err != nil || !bytes.Equal(data, updated) {
		t.Fatalf("edited override settings: %q, %v", data, err)
	}
}

func TestChangedInstalledBundleCannotBeSelected(t *testing.T) {
	for _, path := range []string{"pomeranian-frontend", "pomeranian-bindings", "pomec", "pomeranian-tools.json", "build-manifest.json", "receipt"} {
		t.Run(path, func(t *testing.T) {
			m := newTestManager(t)
			for _, v := range []string{"0.3.1", "0.3.2"} {
				command(t, m, "self", "install", "--from", fixture(t, v, false))
			}
			write(t, filepath.Join(m.root, "0.3.1", path), []byte("changed"))
			if err := m.run(context.Background(), []string{"use", "0.3.1"}, io.Discard); err == nil {
				t.Fatal("changed file accepted")
			}
			if got := invoke(t, m, "version"); got != "pomec 0.3.2\n" {
				t.Fatal(got)
			}
		})
	}
}

func TestPreserveUnmanagedCommand(t *testing.T) {
	m := newTestManager(t)
	path := filepath.Join(m.bin, "pomec")
	write(t, path, []byte("unmanaged"))
	err := m.run(context.Background(), []string{"self", "install", "--from", fixture(t, "0.3.1", false)}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "refusing") {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != "unmanaged" {
		t.Fatal("overwrote command")
	}
}
