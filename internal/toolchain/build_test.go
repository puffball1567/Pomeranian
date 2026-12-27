package toolchain

import (
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/buildinfo"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise the release-selection and checkout boundary without using the
// public network or compiling C++ in the fast CI job.
func TestBuildsPublishedSourcesOnly(t *testing.T) {
	for _, tc := range []struct {
		name, module, launcherVersion string
		changed, managesChecker       bool
		args                          []string
	}{
		{name: "update legacy module", module: "go-to-nim", args: []string{"self", "update", "--jobs", "3"}},
		{name: "update with target checker pin", module: buildinfo.ModulePath, launcherVersion: "v0.3.1", managesChecker: true, args: []string{"self", "update", "--jobs", "3", "--version", "v0.3.2"}},
		{name: "install launcher release", module: buildinfo.ModulePath, launcherVersion: "v0.3.2", args: []string{"self", "install", "--jobs", "3"}},
		{name: "install explicit release", module: buildinfo.ModulePath, launcherVersion: "v0.3.3", args: []string{"self", "install", "--jobs", "3", "--version", "v0.3.2"}},
		{name: "switch to an explicit prerelease", module: buildinfo.ModulePath, launcherVersion: "v0.3.3", args: []string{"use", "--jobs", "3", "0.3.2"}},
		{name: "reject changed sources", module: buildinfo.ModulePath, launcherVersion: "v0.3.2", changed: true, args: []string{"self", "install", "--jobs", "3"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newTestManager(t)
			command(t, m, "self", "install", "--from", fixture(t, "0.3.1", false))
			m.moduleVersion = tc.launcherVersion
			root := t.TempDir()
			for _, dir := range []string{"frontend/cpp", "internal", "kir", "tools"} {
				if err := os.MkdirAll(filepath.Join(root, dir), 0755); err != nil {
					t.Fatal(err)
				}
			}
			mod := []byte("module " + tc.module + "\n\ngo 1.23\n")
			write(t, filepath.Join(root, "go.mod"), mod)
			artifact := fixture(t, "0.3.2", false)
			manifest, err := os.ReadFile(filepath.Join(artifact, "build-manifest.json"))
			if err != nil {
				t.Fatal(err)
			}
			b, err := bundle.Decode(manifest)
			if err != nil {
				t.Fatal(err)
			}
			b.SourceFiles["go.mod"] = hash(mod)
			if tc.managesChecker {
				marker := []byte("package main\n")
				file := filepath.Join(root, managedCheckerBootstrap)
				if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
					t.Fatal(err)
				}
				write(t, file, marker)
				b.SourceFiles[managedCheckerBootstrap] = hash(marker)
			}
			manifest, err = json.Marshal(b)
			if err != nil {
				t.Fatal(err)
			}
			write(t, filepath.Join(artifact, "build-manifest.json"), manifest)
			if err := b.VerifySources(root); err != nil {
				t.Fatal(err)
			}
			if tc.changed {
				write(t, filepath.Join(root, "internal/extra.go"), []byte("changed"))
			}
			r := release{Tag: "v0.3.2", Preview: tc.launcherVersion != "", Assets: []asset{{Name: "build-manifest.json", Digest: "sha256:" + hash(manifest)}}}
			m.fetch = func(_ context.Context, url string, _ int64) ([]byte, error) {
				switch url {
				case api + "?per_page=100&page=1":
					if r.Preview {
						t.Fatal("exact selection must skip release discovery")
					}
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
if [ "$1" = list ]; then
  test "$2" = -m
  test "$3" = '-f={{.Path}}'
  sed -n 's/^module //p' go.mod
  exit
fi
echo "$@" > "$BUILD_LOG"
test "$1" = run
test "$3" = "-ldflags=-X=$SAMPLE_MODULE/internal/buildinfo.Version=0.3.2"
test "$4" = ./tools/pomeranian-bootstrap
test "$5" = "$SAMPLE_CHECKER_FLAG"
test "$6" = "$SAMPLE_CHECKER_PATH"
test "$7" = -out
test "$9" = -jobs
test "${10}" = 3
cp -R "$SAMPLE_BUNDLE" "$8"
`))
			write(t, filepath.Join(bin, "clang++"), []byte("#!/bin/sh\nexit 1\n"))
			checker := filepath.Join(bin, "koichiro")
			reportedVersion := checkerVersion
			if tc.managesChecker {
				// The launcher's resolver rejects this version. Only the
				// selected bootstrap can decide whether this override fits.
				reportedVersion = "123.0.0"
				t.Setenv("SAMPLE_CHECKER_FLAG", "-managed-checker-cache")
				t.Setenv("SAMPLE_CHECKER_PATH", m.root)
			} else {
				t.Setenv("SAMPLE_CHECKER_FLAG", "-koichiro")
				t.Setenv("SAMPLE_CHECKER_PATH", checker)
			}
			write(t, checker, []byte("#!/bin/sh\necho koichiro "+reportedVersion+"\n"))
			t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
			t.Setenv("KIR_KOICHIRO", checker)
			t.Setenv("SAMPLE_REPO", root)
			t.Setenv("SAMPLE_BUNDLE", artifact)
			t.Setenv("SAMPLE_MODULE", tc.module)
			log := filepath.Join(bin, "build")
			t.Setenv("BUILD_LOG", log)
			err = m.run(context.Background(), tc.args, io.Discard)
			if tc.changed {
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
