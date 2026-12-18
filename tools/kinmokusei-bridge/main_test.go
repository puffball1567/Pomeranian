package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLauncherRejectsInvalidArguments(t *testing.T) {
	for _, tc := range []struct {
		frontend, backend string
		inputs            []string
		want              string
	}{
		{"", "kir", []string{"source.km"}, "frontend-root"},
		{"missing", "native", []string{"source.km"}, "unsupported backend"},
		{"missing", "cpp", nil, "source file"},
	} {
		if err := execute(context.Background(), tc.frontend, "missing", tc.backend, "result", false, false, "", tc.inputs); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("got %v, want %s", err, tc.want)
		}
	}
}

func TestLanguageLauncherRejectsLegacyModes(t *testing.T) {
	for _, mode := range []struct {
		backend string
		tests   bool
	}{{"go", false}, {"cpp", true}} {
		err := executeMode(context.Background(), "missing", "missing", mode.backend, "result", mode.tests, false, "", []string{"missing.km"}, "", false, true)
		if err == nil || !strings.Contains(err.Error(), "-language does not support") {
			t.Fatalf("got %v", err)
		}
	}
}

func TestLauncherRejectsInvalidExecutableModes(t *testing.T) {
	for _, tc := range []struct {
		backend string
		tests   bool
	}{{"kir", false}, {"go", true}, {"cpp", true}} {
		err := execute(context.Background(), "missing", "missing", tc.backend, "result", tc.tests, true, "", []string{"input.km"})
		if err == nil || !strings.Contains(err.Error(), "-executable requires") {
			t.Fatalf("invalid executable mode: %v", err)
		}
	}
}

func TestLauncherCleansOnCancellation(t *testing.T) {
	dir := t.TempDir()
	frontend := filepath.Join(dir, "frontend")
	project := filepath.Join(dir, "backend")
	bridge := filepath.Join(project, "integration", "kinmokusei")
	temp := filepath.Join(dir, "scratch")
	for path, module := range map[string]string{frontend: "github.com/puffball1567/kinmokusei", project: "github.com/puffball1567/pomeranian", bridge: "github.com/puffball1567/kinmokusei/kirbridge"} {
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, "go.mod"), []byte("module "+module+"\n\ngo 1.23\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(temp, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", temp)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := execute(ctx, frontend, bridge, "kir", "result", false, false, "", []string{"input.km"}); err == nil {
		t.Fatal("cancelled build succeeded")
	}
	files, err := os.ReadDir(temp)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Fatalf("launcher leaked %d temporary entries", len(files))
	}
	data, err := os.ReadFile(filepath.Join(bridge, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "replace") {
		t.Fatal("launcher modified checked-in module")
	}
}
