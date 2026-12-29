package sourcepackages

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPackageGraphUpdateAndUninstall(t *testing.T) {
	workspace := graphWorkspace(t)
	ctx := context.Background()
	base := makeGraphRepository(t, workspace, "base", nil)
	wrapper := makeGraphRepository(t, workspace, "wrapper", []byte(`{"version":1,"dependencies":{"core":{"repository":"../base","version":"^1.2.0"}}}`))
	publishGraphRelease(t, base, "v1.2.0", "base 1.2")
	publishGraphRelease(t, wrapper, "v1.0.0", "wrapper")
	project := makeGraphProject(t, workspace, "app")
	manage := func(action string, args ...string) {
		t.Helper()
		if err := Manage(ctx, Options{Project: project, Action: action, Entry: "index.pome", Arguments: args}, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	manage("install", "left", "../wrapper", "1.0.0")
	manage("install", "right", "../wrapper", "1.0.0")
	publishGraphRelease(t, base, "v1.3.0", "base 1.3")
	publishGraphRelease(t, base, "v2.0.0", "base 2.0")
	manage("update", "left")
	lock, err := readLock(filepath.Dir(project))
	if err != nil {
		t.Fatal(err)
	}
	left := lock.Packages["left"]
	right := lock.Packages["right"]
	if left.Tree != right.Tree || left.Children["core"].Version != "1.3.0" || right.Children["core"].Version != "1.2.0" {
		t.Fatalf("named update did not preserve separate dependency resolutions: %+v", lock)
	}
	locations, release, err := Open(ctx, project)
	if err != nil {
		t.Fatal(err)
	}
	if len(locations) != 4 || locations[0].Scope == locations[1].Scope {
		t.Fatal("same package source with different child pins shared an import scope", locations)
	}
	release()
	fresh := makeGraphProject(t, workspace, "fresh")
	locked, err := os.ReadFile(LockPath(project))
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(LockPath(fresh), locked, 0644); err != nil {
		t.Fatal(err)
	}
	if err = Manage(ctx, Options{Project: fresh, Action: "install"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	restored, err := os.ReadFile(LockPath(fresh))
	if err != nil || string(locked) != string(restored) {
		t.Fatalf("restore changed the transitive lock: %v", err)
	}
	manage("uninstall", "left")
	store := filepath.Join(filepath.Dir(project), ".pomec", "packages")
	if _, err = os.Stat(filepath.Join(store, left.Children["core"].Tree)); !os.IsNotExist(err) {
		t.Fatal("uninstall retained an unreferenced transitive snapshot")
	}
	for _, digest := range []string{right.Tree, right.Children["core"].Tree} {
		if _, err = os.Stat(filepath.Join(store, digest)); err != nil {
			t.Fatal("uninstall removed a still-referenced snapshot", err)
		}
	}
	manage("uninstall", "right")
	entries, err := os.ReadDir(store)
	if err != nil || len(entries) != 0 {
		t.Fatal("uninstall left unused source files", entries, err)
	}
}

func TestPackageGraphRejectsCycleBeforePublishing(t *testing.T) {
	workspace := graphWorkspace(t)
	a := makeGraphRepository(t, workspace, "a", []byte(`{"version":1,"dependencies":{"b":{"repository":"../b","version":"1.0.0"}}}`))
	b := makeGraphRepository(t, workspace, "b", []byte(`{"version":1,"dependencies":{"a":{"repository":"../a","version":"1.0.0"}}}`))
	publishGraphRelease(t, a, "v1.0.0", "a")
	publishGraphRelease(t, b, "v1.0.0", "b")
	project := makeGraphProject(t, workspace, "app")
	err := Manage(context.Background(), Options{Project: project, Action: "install", Entry: "index.pome",
		Arguments: []string{"a", "../a", "1.0.0"}}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "cyclic source package dependency") {
		t.Fatalf("expected dependency cycle rejection, got %v", err)
	}
	if _, err = os.Stat(LockPath(project)); !os.IsNotExist(err) {
		t.Fatal("failed graph install published a lock")
	}
	entries, err := os.ReadDir(filepath.Join(filepath.Dir(project), ".pomec", "packages"))
	if err != nil || len(entries) != 0 {
		t.Fatal("failed graph install retained staged packages", entries, err)
	}
}

func TestRemoteManifestCannotSelectLocalRepository(t *testing.T) {
	for _, repository := range []string{"../local", "/local", "file:///local"} {
		if _, err := childRepository("https://example.invalid/wrapper", repository); err == nil {
			t.Fatalf("accepted remote manifest with local repository %q", repository)
		}
	}
}

func TestLegacyLockRestoresWithoutAddingManifest(t *testing.T) {
	workspace := graphWorkspace(t)
	repository := makeGraphRepository(t, workspace, "legacy", []byte(`{"version":1,"dependencies":{"absent":{"repository":"../absent","version":"1.0.0"}}}`))
	if err := os.WriteFile(filepath.Join(repository, "pomec.compat.json"), []byte(`{"version":1,"targets":{"linux-x86_64":{"compiler":"gcc"}}}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repository, "compile_commands.json"), []byte("[]"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repository, "CMakeLists.txt"), []byte("set(CMAKE_CXX_COMPILER g++)"), 0644); err != nil {
		t.Fatal(err)
	}
	publishGraphRelease(t, repository, "v1.0.0", "existing project source")
	ctx := context.Background()
	commit, err := gitOutput(ctx, "-C", repository, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	old := dependency{Repository: "../legacy", Requirement: "1.0.0", Entry: "index.pome", Version: "1.0.0", Commit: commit}
	old, _, err = fetchPackage(ctx, t.TempDir(), repository, old, release{})
	if err != nil {
		t.Fatal(err)
	}
	project := makeGraphProject(t, workspace, "app")
	if err = writeLock(ctx, project, lockFile{Version: 1, Packages: map[string]dependency{"legacy": old}}); err != nil {
		t.Fatal(err)
	}
	if err = Manage(ctx, Options{Project: project, Action: "install"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	locations, closeLocations, err := Open(ctx, project)
	if err != nil {
		t.Fatal(err)
	}
	defer closeLocations()
	if len(locations) != 1 {
		t.Fatal("legacy restore added a transitive dependency", locations)
	}
	if _, err = os.Stat(filepath.Join(locations[0].Root, manifestName)); !os.IsNotExist(err) {
		t.Fatal("legacy restore changed the locked snapshot", err)
	}
	if _, err = os.Stat(filepath.Join(locations[0].Root, "pomec.compat.json")); !os.IsNotExist(err) {
		t.Fatal("legacy restore added compatibility data", err)
	}
	if _, err = os.Stat(filepath.Join(locations[0].Root, "compile_commands.json")); !os.IsNotExist(err) {
		t.Fatal("legacy restore added command database", err)
	}
	if _, err = os.Stat(filepath.Join(locations[0].Root, "CMakeLists.txt")); !os.IsNotExist(err) {
		t.Fatal("legacy restore added build script", err)
	}
}

func graphWorkspace(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("source package installation currently requires Linux")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git is required")
	}
	return t.TempDir()
}

func graphGit(t *testing.T, args ...string) {
	t.Helper()
	if _, err := gitOutput(context.Background(), args...); err != nil {
		t.Fatal(err)
	}
}

func makeGraphRepository(t *testing.T, parent, name string, manifest []byte) string {
	t.Helper()
	repository := filepath.Join(parent, name)
	graphGit(t, "init", "--quiet", repository)
	if manifest != nil {
		if err := os.WriteFile(filepath.Join(repository, manifestName), manifest, 0644); err != nil {
			t.Fatal(err)
		}
	}
	return repository
}

func publishGraphRelease(t *testing.T, repository, tag, source string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(repository, "index.pome"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
	graphGit(t, "-C", repository, "add", "--", ".")
	graphGit(t, "-C", repository, "-c", "user.name=Package Test", "-c", "user.email=packages@example.invalid", "commit", "-qm", tag)
	graphGit(t, "-C", repository, "tag", tag)
}

func makeGraphProject(t *testing.T, parent, name string) string {
	t.Helper()
	dir := filepath.Join(parent, name)
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(dir, "pomec.json")
	if err := os.WriteFile(project, []byte(`{"version":1}`), 0644); err != nil {
		t.Fatal(err)
	}
	return project
}
