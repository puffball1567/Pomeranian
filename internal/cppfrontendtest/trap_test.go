package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/kir"
	"github.com/puffball1567/pomeranian/testsupport/nativefailstoptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func checkCPPFrontendTrap(t *testing.T, source string) {
	t.Helper()
	frontend := buildFrontend(t)
	data, diagnostic, err := invoke(t, frontend, source)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	code, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	code, err = nativefailstoptest.ObserveCPP(code)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "trap.cpp")
	binary := filepath.Join(dir, "trap")
	if err := os.WriteFile(path, code, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-O2", "-fsanitize=undefined", "-fno-sanitize-recover=all", path, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("compile: %v %s", err, out)
	}
	ctxRun, cancelRun := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelRun()
	out, err := exec.CommandContext(ctxRun, binary).CombinedOutput()
	if !nativefailstoptest.Stopped(err) || ctxRun.Err() != nil || strings.Contains(string(out), "runtime error:") {
		t.Fatalf("expected explicit trap without undefined arithmetic: %v %s", err, out)
	}
}
