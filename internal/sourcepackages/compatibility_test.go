package sourcepackages

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/nativecompat"
)

func TestCompatibilityLifecycle(t *testing.T) {
	w := graphWorkspace(t)
	ctx := context.Background()
	base := makeGraphRepository(t, w, "native", nil)
	wrapper := makeGraphRepository(t, w, "wrapper", []byte(`{"version":1,"dependencies":{"native":{"repository":"../native","version":"^1.0.0"}}}`))
	publishGraphRelease(t, wrapper, "v1.0.0", "wrapper")
	publish := func(tag, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(base, nativecompat.Filename), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
		publishGraphRelease(t, base, tag, "same source")
	}
	const initial = `{"version":1,"targets":{"linux-x86_64":{"compiler":"gcc","fileArgumentEvaluation":{"src/a.cpp":"right-to-left"}}}}`
	publish("v1.0.0", initial)
	project := makeGraphProject(t, w, "consumer")
	run := func(action string, args ...string) error {
		return Manage(ctx, Options{Project: project, Action: action, Arguments: args}, io.Discard)
	}
	if err := run("install", "wrapper", "../wrapper", "1.0.0"); err != nil {
		t.Fatal(err)
	}
	locked := func() []byte {
		t.Helper()
		data, err := os.ReadFile(LockPath(project))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	before := locked()
	if !bytes.Contains(before, []byte("right-to-left")) {
		t.Fatal(string(before))
	}
	project = makeGraphProject(t, w, "restored")
	if err := os.WriteFile(LockPath(project), before, 0644); err != nil {
		t.Fatal(err)
	}
	if err := run("install"); err != nil || !bytes.Equal(locked(), before) {
		t.Fatal("restore", err)
	}
	locs, closeGraph, err := Open(ctx, project)
	if err != nil {
		t.Fatal(err)
	}
	closeGraph()
	if len(locs) != 2 || locs[1].Name != "native" {
		t.Fatal(locs)
	}
	if p, ok := locs[1].Compatibility.Lookup("linux-x86_64", "src/a.cpp"); !ok || p.ArgumentEvaluation != "right-to-left" {
		t.Fatal("missing nested declaration", p)
	}
	tampered := bytes.ReplaceAll(before, []byte("right-to-left"), []byte("left-to-right"))
	if err := os.WriteFile(LockPath(project), tampered, 0644); err != nil {
		t.Fatal(err)
	}
	if _, release, err := Open(ctx, project); err == nil {
		release()
		t.Fatal("accepted altered lock declaration")
	}
	if err := os.WriteFile(LockPath(project), before, 0644); err != nil {
		t.Fatal(err)
	}
	publish("v1.1.0", `{"version":1,"targets":{"linux-x86_64":{"command":"unexpected"}}}`)
	if err := run("update"); err == nil || !strings.Contains(err.Error(), nativecompat.Filename) || !bytes.Equal(before, locked()) {
		t.Fatal("invalid update must preserve lock", err)
	}
	publish("v1.2.0", strings.ReplaceAll(initial, "right-to-left", "left-to-right"))
	if err := run("update"); err != nil || !bytes.Contains(locked(), []byte("left-to-right")) {
		t.Fatal("changed compatibility metadata", err)
	}
}

func TestDatabaseOnlyPackageRestore(t *testing.T) {
	ctx := context.Background()
	w := graphWorkspace(t)
	base := makeGraphRepository(t, w, "db", nil)
	const database = `[{"directory":".","file":"src/a.cpp","arguments":["g++-14","-std=c++20","-DSECRET=private","-c","src/a.cpp"]}]`
	if err := os.WriteFile(filepath.Join(base, nativecompat.DatabaseName), []byte(database), 0644); err != nil {
		t.Fatal(err)
	}
	publishGraphRelease(t, base, "v1.0.0", "package source")
	install := func(project string, args ...string) {
		t.Helper()
		if err := Manage(ctx, Options{Project: project, Action: "install", Arguments: args}, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	project := makeGraphProject(t, w, "consumer")
	install(project, "demo", "../db", "^1.0.0")
	lock, err := os.ReadFile(LockPath(project))
	if err != nil || bytes.Contains(lock, []byte("SECRET")) || !bytes.Contains(lock, []byte("gcc")) {
		t.Fatal("expected only compiler observations in the lock", err)
	}
	restored := makeGraphProject(t, w, "restored")
	if err = os.WriteFile(LockPath(restored), lock, 0644); err != nil {
		t.Fatal(err)
	}
	install(restored)
	locs, release, err := Open(ctx, restored)
	if err != nil {
		t.Fatal(err)
	}
	release()
	if len(locs) != 1 || locs[0].Compatibility == nil || locs[0].Compatibility.Database == nil {
		t.Fatal(locs)
	}
	if err = locs[0].Compatibility.CheckHosted("linux-x86_64"); err == nil || !strings.Contains(err.Error(), "gcc") {
		t.Fatal("lost GCC requirement", err)
	}
	if err = os.WriteFile(filepath.Join(locs[0].Root, nativecompat.DatabaseName), []byte("[]"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, release, err = Open(ctx, restored); err == nil {
		release()
		t.Fatal("accepted changed compilation database")
	}
}
