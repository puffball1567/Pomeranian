package toolchain

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRemoteOrderAndUpdatePolicy(t *testing.T) {
	m := newTestManager(t)
	for _, v := range []string{"0.3.1", "0.10.0", "0.11.0"} {
		command(t, m, "self", "install", "--from", fixture(t, v, false))
	}
	command(t, m, "use", "0.3.1")
	assets := []asset{{Name: "build-manifest.json", Digest: "sha256:" + hash(nil)}}
	data, _ := json.Marshal([]release{
		{Tag: "v0.11.0", Preview: true, Assets: assets}, {Tag: "v0.10.0", Assets: assets}, {Tag: "v0.9.0", Assets: assets},
		{Tag: "v2.0.0", Draft: true, Assets: assets}, {Tag: "v3.0.0"}, {Tag: "v0.2.0", Assets: assets}, {Tag: "v0.12.0-rc.1", Assets: assets},
	})
	m.fetch = func(_ context.Context, url string, _ int64) ([]byte, error) {
		if !strings.HasPrefix(url, api+"?") {
			t.Fatalf("unexpected download %s", url)
		}
		return data, nil
	}
	if got := command(t, m, "versions", "--remote"); got != "  v0.11.0 (prerelease)\n  v0.10.0\n  v0.9.0\n" {
		t.Fatal(got)
	}
	if got := command(t, m, "self", "update", "--check"); !strings.Contains(got, "v0.3.1 -> v0.10.0") {
		t.Fatal(got)
	}
	if got, _ := m.active(); got != "0.3.1" {
		t.Fatal("check changed selection")
	}
	command(t, m, "self", "update")
	if got, _ := m.active(); got != "0.10.0" {
		t.Fatal(got)
	}
	command(t, m, "self", "update", "--prerelease")
	command(t, m, "self", "update")
	if got, _ := m.active(); got != "0.11.0" {
		t.Fatal("implicit downgrade", got)
	}
}

func TestReleaseManifestIntegrity(t *testing.T) {
	m := newTestManager(t)
	data, err := os.ReadFile(filepath.Join(fixture(t, "0.10.0", false), "build-manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	meta, _ := json.Marshal(release{Tag: "v0.10.0", Assets: []asset{{Name: "build-manifest.json", Digest: "sha256:" + hash(data)}}})
	m.fetch = func(_ context.Context, url string, _ int64) ([]byte, error) {
		if strings.Contains(url, "/tags/") {
			return meta, nil
		}
		return data, nil
	}
	if _, err := m.manifest(context.Background(), "0.10.0"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.manifest(context.Background(), "0.10.1"); err == nil {
		t.Fatal("accepted wrong tag")
	}
	data = append(data, ' ')
	if _, err := m.manifest(context.Background(), "0.10.0"); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatal(err)
	}
}

func TestUnavailableReleaseNeverRunsInstaller(t *testing.T) {
	m := newTestManager(t)
	m.fetch = func(_ context.Context, _ string, _ int64) ([]byte, error) { return []byte("[]"), nil }
	for _, args := range [][]string{{"self", "install"}, {"self", "update", "--check"}, {"use", "--offline", "0.3.1"}} {
		if err := m.run(context.Background(), args, io.Discard); err == nil {
			t.Fatal(args)
		}
	}
	if _, err := os.Stat(m.root); !os.IsNotExist(err) {
		t.Fatal("unexpected installation")
	}
	if got := command(t, m, "versions", "--remote"); !strings.Contains(got, "No compiler versions") {
		t.Fatal(got)
	}
}

func TestOfficialCheckerRejectsChangedFiles(t *testing.T) {
	m := newTestManager(t)
	if err := m.preflight(); err != nil {
		t.Fatal(err)
	}
	m.fetch = func(_ context.Context, url string, _ int64) ([]byte, error) {
		if url != checkerURL {
			t.Fatal(url)
		}
		return []byte("changed"), nil
	}
	if _, err := m.officialChecker(context.Background()); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatal(err)
	}
	write(t, filepath.Join(m.root, checkerName, "koichiro"), []byte("changed"))
	if _, err := m.officialChecker(context.Background()); err == nil {
		t.Fatal("accepted changed checker")
	}
}
