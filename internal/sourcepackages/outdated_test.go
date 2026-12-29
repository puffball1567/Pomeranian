package sourcepackages

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOutdatedVersionPaths(t *testing.T) {
	w := graphWorkspace(t)
	lib := makeGraphRepository(t, w, "lib", nil)
	publishGraphRelease(t, lib, "v1.0.0", "initial")
	parent := makeGraphRepository(t, w, "parent", []byte(`{"version":1,"dependencies":{"pin":{"repository":"../lib","version":"1.0.0"}}}`))
	publishGraphRelease(t, parent, "v1.0.0", "wrapper")
	project := makeGraphProject(t, w, "app")
	ctx := context.Background()
	for _, args := range [][]string{{"wrapper", "../parent", "1.0.0"}, {"dep", "../lib", "^1.0.0"}, {"fixed", "../lib", "1.0.0"}} {
		if err := Manage(ctx, Options{Project: project, Action: "install", Arguments: args}, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := Outdated(ctx, project, nil, false)
	if err != nil || len(rows) != 0 {
		t.Fatal(rows, err)
	}
	publishGraphRelease(t, lib, "v1.10.0", "minor")
	publishGraphRelease(t, lib, "v1.2.0", "smaller minor")
	publishGraphRelease(t, lib, "v2.0.0", "stable")
	publishGraphRelease(t, lib, "v3.0.0-rc.1", "preview")
	rows, err = Outdated(ctx, project, nil, false)
	if err != nil || len(rows) != 2 {
		t.Fatal(rows, err)
	}
	if rows[0] != (VersionStatus{"dep", "1.0.0", "^1.0.0", "1.10.0", "2.0.0", "update"}) ||
		rows[1] != (VersionStatus{"fixed", "1.0.0", "1.0.0", "1.0.0", "2.0.0", "upgrade"}) {
		t.Fatal(rows)
	}
	rows, err = Outdated(ctx, project, []string{"wrapper"}, true)
	if err != nil || len(rows) != 2 || rows[0].Action != "current" || rows[1].Name != "wrapper/pin" || rows[1].Action != "parent" {
		t.Fatal(rows, err)
	}
	if _, err = Outdated(ctx, project, []string{"unknown"}, false); err == nil {
		t.Fatal("unknown name accepted")
	}
	graphGit(t, "-C", lib, "tag", "-d", "v1.0.0")
	rows, err = Outdated(ctx, project, []string{"fixed"}, false)
	if err != nil || len(rows) != 1 || rows[0].Action != "no-match" || rows[0].Wanted != "" {
		t.Fatal(rows, err)
	}
}

func TestOutdatedPrereleaseAndTagSnapshot(t *testing.T) {
	w := graphWorkspace(t)
	lib := makeGraphRepository(t, w, "lib", nil)
	publishGraphRelease(t, lib, "v2.0.0-rc.1", "candidate")
	project := makeGraphProject(t, w, "app")
	ctx := context.Background()
	if err := Manage(ctx, Options{Project: project, Action: "install", Arguments: []string{"lib", "../lib", ">=2.0.0-rc.1 <2.0.0"}}, io.Discard); err != nil {
		t.Fatal(err)
	}
	index := make(releaseIndex)
	if _, err := index.list(ctx, lib); err != nil {
		t.Fatal(err)
	}
	publishGraphRelease(t, lib, "v2.0.0-rc.2", "candidate 2")
	if got, err := index.list(ctx, lib); err != nil || len(got) != 1 {
		t.Fatal("tags changed within an invocation", err, got)
	}
	rows, err := Outdated(ctx, project, nil, false)
	if err != nil || len(rows) != 1 || rows[0].Wanted != "2.0.0-rc.2" || rows[0].Latest != "" || rows[0].Action != "update" {
		t.Fatal(rows, err)
	}
}

func TestHostedUpdateProtectsTransitiveGraph(t *testing.T) {
	w := graphWorkspace(t)
	ctx := context.Background()
	lib := makeGraphRepository(t, w, "lib", nil)
	publish := func(tag, driver, standard string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(lib, "Makefile"), []byte("CXX="+driver+"\nCXXFLAGS=-std="+standard+"\n"), 0644); err != nil {
			t.Fatal(err)
		}
		publishGraphRelease(t, lib, tag, "dependency "+tag)
	}
	publish("v1.0.0", "clang++-16", "c++17")
	parent := makeGraphRepository(t, w, "parent", []byte(`{"version":1,"dependencies":{"math":{"repository":"../lib","version":"^1.0.0"}}}`))
	publishGraphRelease(t, parent, "v1.0.0", "wrapper")
	project := makeGraphProject(t, w, "app")
	if err := Manage(ctx, Options{Project: project, Action: "install", Arguments: []string{"wrapper", "../parent", "1.0.0"}}, io.Discard); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(LockPath(project))
	if err != nil {
		t.Fatal(err)
	}
	fresh := makeGraphProject(t, w, "fresh")
	if err = os.WriteFile(LockPath(fresh), before, 0644); err != nil {
		t.Fatal(err)
	}
	store := filepath.Join(filepath.Dir(project), ".pomec", "packages")
	for _, tc := range []struct{ tag, driver, want string }{{"v1.1.0", "g++-14", "gcc"}, {"v1.2.0", "$(TOOL)", "unresolved compiler"}} {
		publish(tc.tag, tc.driver, "c++20")
		for _, path := range []string{fresh, project} {
			var out bytes.Buffer
			err = Manage(ctx, Options{Project: path, Action: "update", DryRun: path == fresh, RequireHosted: true}, &out)
			if err == nil || !strings.Contains(err.Error(), "wrapper/math") || !strings.Contains(err.Error(), tc.want) {
				t.Fatal(out.String(), err)
			}
			if path == fresh && !strings.Contains(out.String(), "c++17 -> c++20") {
				t.Fatal(out.String())
			}
			data, readErr := os.ReadFile(LockPath(path))
			if readErr != nil || !bytes.Equal(data, before) {
				t.Fatal("published failed update", readErr)
			}
		}
		entries, err := os.ReadDir(store)
		if err != nil || len(entries) != 2 {
			t.Fatal("failed update left snapshots", entries, err)
		}
	}
	if _, err = Outdated(ctx, fresh, nil, true); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(filepath.Dir(fresh), ".pomec")); !os.IsNotExist(err) {
		t.Fatal("preview wrote local state", err)
	}
	publish("v1.3.0", "clang++-18", "c++20")
	if err = Manage(ctx, Options{Project: project, Action: "update", RequireHosted: true}, io.Discard); err != nil {
		t.Fatal(err)
	}
	lock, err := readLock(filepath.Dir(project))
	if err != nil || lock.Packages["wrapper"].Children["math"].Version != "1.3.0" {
		t.Fatal(lock, err)
	}
}
