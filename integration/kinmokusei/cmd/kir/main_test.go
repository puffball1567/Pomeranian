package main

import (
	"bytes"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLanguageRejectsInvalidModes(t *testing.T) {
	for _, args := range [][]string{
		{"-emit", "go", "missing.km"}, {"-emit", "header", "missing.km"},
		{"-executable", "-emit", "ir", "missing.km"},
		{"-executable", "-library", "sample", "missing.km"}, {},
	} {
		var out, diagnostics bytes.Buffer
		if err := run(args, &out, &diagnostics); err == nil || out.Len() != 0 {
			t.Fatalf("accepted %v: %v", args, err)
		}
	}
}

func TestLanguageArtifacts(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.km")
	if err := os.WriteFile(path, []byte(`export function add(x:int64):int64{return x+2;}function result():int64{return add(40);}`), 0600); err != nil {
		t.Fatal(err)
	}
	emit := func(args ...string) []byte {
		t.Helper()
		var out, diagnostics bytes.Buffer
		if err := run(append(args, path), &out, &diagnostics); err != nil {
			t.Fatal(err)
		}
		return out.Bytes()
	}
	if _, err := kir.Decode(emit("-emit", "ir")); err != nil {
		t.Fatal(err)
	}
	if cpp := emit(); !bytes.Contains(cpp, []byte("#include")) {
		t.Fatal("default output is not C++")
	}
	header := emit("-emit", "header", "-library", "sample")
	if !strings.Contains(string(header), "namespace sample") {
		t.Fatal("missing public namespace")
	}
	source := emit("-library", "sample")
	if len(source) == 0 {
		t.Fatal("empty library")
	}
	code := emit("-executable")
	compiler, err := exec.LookPath("clang++")
	if err != nil {
		t.Skip("native compiler unavailable; emission checked")
	}
	cpp := filepath.Join(dir, "main.cpp")
	binary := filepath.Join(dir, "program")
	if err := os.WriteFile(cpp, code, 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(compiler, "-std=c++20", "-Wall", "-Wextra", "-Werror", cpp, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("compile: %v %s", err, out)
	}
	if out, err := exec.Command(binary).CombinedOutput(); err != nil || string(out) != "42\n" {
		t.Fatalf("run: %v %q", err, out)
	}
}

func TestLanguageFailureHasNoPartialOutput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.km")
	if err := os.WriteFile(path, []byte(`function result():int64{return missing;}`), 0600); err != nil {
		t.Fatal(err)
	}
	var out, diagnostics bytes.Buffer
	if err := run([]string{path}, &out, &diagnostics); err == nil || out.Len() != 0 {
		t.Fatalf("partial output: %v", err)
	}
}
