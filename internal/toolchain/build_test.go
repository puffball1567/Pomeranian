package toolchain

import (
	"context"
	"encoding/json"
	"go-to-nim/internal/bundle"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise the release-selection and checkout boundary without using the
// public network or compiling C++ in the fast CI job.
func TestUpdateBuildsPublishedSourcesOnly(t *testing.T) {
	for _, changed := range []bool{false, true} {
		name := "matching"
		if changed {
			name = "changed"
		}
		t.Run(name, func(t *testing.T) {
			m := newTestManager(t)
			command(t, m, "self", "install", "--from", fixture(t, "0.3.1", false))
			root := t.TempDir()
			for _, dir := range []string{"frontend/cpp", "internal", "kir", "tools"} {
				if err := os.MkdirAll(filepath.Join(root, dir), 0755); err != nil {
					t.Fatal(err)
				}
			}
			write(t, filepath.Join(root, "go.mod"), nil)
			artifact := fixture(t, "0.3.2", false)
			manifest, err := os.ReadFile(filepath.Join(artifact, "build-manifest.json"))
			if err != nil {
				t.Fatal(err)
			}
			b, err := bundle.Decode(manifest)
			if err != nil {
				t.Fatal(err)
			}
			if err := b.VerifySources(root); err != nil {
				t.Fatal(err)
			}
			if changed {
				write(t, filepath.Join(root, "internal/extra.go"), []byte("changed"))
			}
			r := release{Tag: "v0.3.2", Assets: []asset{{Name: "build-manifest.json", Digest: "sha256:" + hash(manifest)}}}
			m.fetch = func(_ context.Context, url string, _ int64) ([]byte, error) {
				switch url {
				case api + "?per_page=100&page=1":
					return json.Marshal([]release{r})
				case api + "/tags/v0.3.2":
					return json.Marshal(r)
				case "https://github.com/" + repo + "/releases/download/v0.3.2/build-manifest.json":
					return manifest, nil
				default:
					t.Fatal(url)
					return nil, nil
				}
			}
			bin := t.TempDir()
			write(t, filepath.Join(bin, "git"), []byte(`#!/bin/sh
set -eu
test "$1" = clone
test "$5" = v0.3.2
cp -R "$SAMPLE_REPO" "$7"
`))
			write(t, filepath.Join(bin, "go"), []byte(`#!/bin/sh
set -eu
echo "$@" > "$BUILD_LOG"
test "$1" = run
test "$4" = ./tools/pomeranian-bootstrap
test "$7" = -out
test "$9" = -jobs
test "${10}" = 3
cp -R "$SAMPLE_BUNDLE" "$8"
`))
			write(t, filepath.Join(bin, "clang++"), []byte("#!/bin/sh\nexit 1\n"))
			write(t, filepath.Join(bin, "koichiro"), []byte("#!/bin/sh\necho koichiro 0.4.4\n"))
			t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
			t.Setenv("KIR_KOICHIRO", filepath.Join(bin, "koichiro"))
			t.Setenv("SAMPLE_REPO", root)
			t.Setenv("SAMPLE_BUNDLE", artifact)
			log := filepath.Join(bin, "build")
			t.Setenv("BUILD_LOG", log)
			err = m.run(context.Background(), []string{"self", "update", "--jobs", "3"}, io.Discard)
			if changed {
				if err == nil || !strings.Contains(err.Error(), "inventory") {
					t.Fatal(err)
				}
				if _, err := os.Stat(log); !os.IsNotExist(err) {
					t.Fatal("built unverified sources")
				}
				if got, _ := m.active(); got != "0.3.1" {
					t.Fatal(got)
				}
			} else if err != nil {
				t.Fatal(err)
			} else if got, _ := m.active(); got != "0.3.2" {
				t.Fatal(got)
			}
		})
	}
}
