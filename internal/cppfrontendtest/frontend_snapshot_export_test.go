package cppfrontendtest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCPPFrontendSnapshotExport(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "source")
	if err := os.Mkdir(src, 0700); err != nil {
		t.Fatal(err)
	}
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0700); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(src, "unit.cpp"), "source")
	write(filepath.Join(src, "types.hpp"), "types")
	compiler := filepath.Join(d, "compiler")
	binary := filepath.Join(d, "binary")
	write(compiler, "compiler")
	write(binary, "binary")
	out := filepath.Join(d, "snapshot")
	if err := writeFrontendSnapshot(out, src, compiler, binary); err != nil {
		t.Fatal(err)
	}
	if _, err := readFrontendSnapshot(out, src, compiler); err != nil {
		t.Fatal(err)
	}
	if err := writeFrontendSnapshot(out, src, compiler, binary); err == nil {
		t.Fatal("existing snapshot replaced")
	}
	for _, profile := range []string{"asan", "lsan"} {
		flags := frontendSnapshotProfiles[profile]
		if got := frontendSnapshotProfile(flags); got != profile {
			t.Fatalf("expected %s profile, got %s", profile, got)
		}
		profileDir := filepath.Join(d, profile)
		if err := writeFrontendSnapshot(profileDir, src, compiler, binary, flags...); err != nil {
			t.Fatal(err)
		}
		if _, err := readFrontendSnapshot(profileDir, src, compiler, flags...); err != nil {
			t.Fatal(err)
		}
		if _, err := readFrontendSnapshot(profileDir, src, compiler); err == nil {
			t.Fatalf("accepted %s snapshot as plain", profile)
		}
		if _, err := readFrontendSnapshot(out, src, compiler, flags...); err == nil {
			t.Fatalf("accepted plain snapshot as %s", profile)
		}
	}
	write(filepath.Join(src, "types.hpp"), "changed")
	if _, err := readFrontendSnapshot(out, src, compiler); err == nil {
		t.Fatal("stale exported snapshot accepted")
	}
	failed := filepath.Join(d, "failed")
	if err := writeFrontendSnapshot(failed, src, compiler, filepath.Join(d, "missing")); err == nil {
		t.Fatal("missing binary exported")
	}
	if _, err := os.Stat(failed); !os.IsNotExist(err) {
		t.Fatal("partial snapshot published")
	}
}
