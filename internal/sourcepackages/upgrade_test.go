package sourcepackages

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpgradeNativeDependencies(t *testing.T) {
	w := graphWorkspace(t)
	repo := makeGraphRepository(t, w, "lib", nil)
	publish := func(tag, driver, standard string) {
		t.Helper()
		data := "CXX = " + driver + "\nCXXFLAGS += -std=" + standard + "\n"
		if err := os.WriteFile(filepath.Join(repo, "Makefile"), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
		publishGraphRelease(t, repo, tag, "source "+tag)
	}
	publish("v1.0.0", "clang++", "c++14")
	project := makeGraphProject(t, w, "client")
	o := Options{Project: project}
	run := func(action string, args ...string) (string, error) {
		t.Helper()
		o.Action, o.Arguments = action, args
		var log bytes.Buffer
		err := Manage(context.Background(), o, &log)
		return log.String(), err
	}
	must := func(action string, args ...string) string {
		t.Helper()
		out, err := run(action, args...)
		if err != nil {
			t.Fatal(action, out, err)
		}
		return out
	}
	locked := func() []byte {
		t.Helper()
		data, err := os.ReadFile(LockPath(project))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	check := func(name, version, req, std string) {
		t.Helper()
		lock, err := readLock(filepath.Dir(project))
		if err != nil {
			t.Fatal(err)
		}
		d := lock.Packages[name]
		if d.Version != version || d.Requirement != req || d.Native == nil || d.Native.Standard != std {
			t.Fatal(name, d)
		}
	}
	must("install", "lib", "../lib", "^1.0.0")
	must("install", "pinned", "../lib", "1.0.0")
	publish("v1.2.0", "clang++", "c++17")
	publish("v2.0.0", "g++-14", "c++20")
	publish("v3.0.0-rc.1", "clang++", "c++23")
	before := locked()
	o.DryRun = true
	if out := must("update", "lib"); !strings.Contains(out, "1.0.0 -> 1.2.0") || !bytes.Equal(before, locked()) {
		t.Fatal(out)
	}
	o.DryRun = false
	must("update")
	check("lib", "1.2.0", "^1.0.0", "c++17")
	check("pinned", "1.0.0", "1.0.0", "c++14")
	before = locked()
	o.DryRun = true
	if out := must("upgrade", "lib"); !strings.Contains(out, "1.2.0 -> 2.0.0 [^2.0.0] gcc c++20") || strings.Contains(out, "pinned") || !strings.Contains(out, "unsupported hosted compiler") || !bytes.Equal(before, locked()) {
		t.Fatal(out)
	}
	o.DryRun = false
	o.Compatibility = settingsMap{"lib": {Compiler: "clang"}}
	if _, err := run("upgrade"); err == nil || !bytes.Equal(before, locked()) {
		t.Fatal("bad upgrade replaced lock", err)
	}
	o.Compatibility = nil
	must("upgrade", "lib")
	check("lib", "2.0.0", "^2.0.0", "c++20")
	check("pinned", "1.0.0", "1.0.0", "c++14")
	if err := CheckNative(project, hostedTarget); err == nil || !strings.Contains(err.Error(), "gcc") {
		t.Fatal(err)
	}
	must("upgrade")
	check("pinned", "2.0.0", "^2.0.0", "c++20")
	publish("v2.1.0", "clang++", "c++23")
	must("update")
	check("lib", "2.1.0", "^2.0.0", "c++23")
	if err := CheckNative(project, hostedTarget); err != nil {
		t.Fatal(err)
	}
	if _, err := run("upgrade", "absent"); err == nil {
		t.Fatal("unknown package accepted")
	}
}
