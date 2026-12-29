package sourcepackages

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestPrereleaseInstallUpdateAndRestore(t *testing.T) {
	workspace := graphWorkspace(t)
	repository := makeGraphRepository(t, workspace, "library", nil)
	publishGraphRelease(t, repository, "v1.2.0+build.9", "build nine")
	publishGraphRelease(t, repository, "v1.2.0", "stable one dot two")
	publishGraphRelease(t, repository, "v2.0.0-rc.2", "release candidate two")

	ctx := context.Background()
	index := make(releaseIndex)
	selected, err := index.selectRelease(ctx, repository, "*")
	if err != nil || selected.tag != "v1.2.0" {
		t.Fatalf("bare requirement did not prefer the stable plain tag: %q %v", selected.tag, err)
	}
	selected, err = index.selectRelease(ctx, repository, "1.2.0+build.9")
	if err != nil || selected.tag != "v1.2.0+build.9" {
		t.Fatalf("exact build selector did not select its tag: %q %v", selected.tag, err)
	}

	project := makeGraphProject(t, workspace, "app")
	manage := func(project, action string, args ...string) {
		t.Helper()
		err := Manage(ctx, Options{Project: project, Action: action, Arguments: args}, io.Discard)
		if err != nil {
			t.Fatal(err)
		}
	}
	check := func(project, want string) {
		t.Helper()
		lock, err := readLock(filepath.Dir(project))
		if err != nil || lock.Packages["kit"].Version != want {
			t.Fatalf("expected kit %s, got %+v, error %v", want, lock, err)
		}
	}
	manage(project, "install", "kit", "../library", ">=2.0.0-rc.1 <3.0.0")
	check(project, "2.0.0-rc.2")
	publishGraphRelease(t, repository, "v2.0.0-rc.10", "release candidate ten")
	publishGraphRelease(t, repository, "v2.1.0-beta.1", "an unrelated preview")
	manage(project, "update", "kit")
	check(project, "2.0.0-rc.10")

	wrapper := makeGraphRepository(t, workspace, "wrapper",
		[]byte(`{"version":1,"dependencies":{"preview":{"repository":"../library","version":"2.1.0-beta.1"}}}`))
	publishGraphRelease(t, wrapper, "v1.0.0", "release with a preview dependency")
	wrapped := makeGraphProject(t, workspace, "wrapped")
	manage(wrapped, "install", "feature", "../wrapper", "1.0.0")
	wrappedLock, err := readLock(filepath.Dir(wrapped))
	if err != nil || wrappedLock.Packages["feature"].Children["preview"].Version != "2.1.0-beta.1" {
		t.Fatalf("prerelease requirement from the package manifest did not resolve: %+v %v", wrappedLock, err)
	}

	fresh := makeGraphProject(t, workspace, "fresh")
	lock, err := os.ReadFile(LockPath(project))
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(LockPath(fresh), lock, 0644); err != nil {
		t.Fatal(err)
	}
	publishGraphRelease(t, repository, "v2.0.0", "stable two")
	manage(fresh, "install")
	check(fresh, "2.0.0-rc.10")
	manage(project, "update", "kit")
	check(project, "2.0.0")
}
