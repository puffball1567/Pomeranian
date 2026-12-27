package projectcache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScopeCorruptionAndCleanup(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := t.TempDir()
	project := filepath.Join(root, "pomec.json")
	s, err := Open(project)
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(root, "app")
	if err := os.WriteFile(exe, []byte("program"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := s.Record(project, exe); err != nil {
		t.Fatal(err)
	}
	if err := s.Save("app", "current", exe); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Load("app", "old"); ok {
		t.Fatal("accepted stale object")
	}
	if b, ok := s.Load("app", "current"); !ok || string(b) != "program" {
		t.Fatal("missing cached object")
	}
	if err := s.write(s.objectPath("app", "current"), object{"current", "invalid", []byte("changed")}); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Load("app", "current"); ok {
		t.Fatal("accepted corrupt object")
	}
	if n, err := s.Clean(project, true); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if _, err := os.Stat(exe); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, []byte("edited"), 0700); err != nil {
		t.Fatal(err)
	}
	if n, err := s.Clean(project, false); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	if err := s.Record(project, exe); err != nil {
		t.Fatal(err)
	}
	if n, err := s.Clean(project, false); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if _, err := os.Stat(exe); !os.IsNotExist(err) {
		t.Fatal("tracked output not removed")
	}
}
