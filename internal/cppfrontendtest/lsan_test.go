package cppfrontendtest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Clang's standalone LSan runtime does not provide the UBSan float-cast
// handler. Keep float-cast instrumentation in the other matrix entries,
// including the dedicated UBSan builds, and preserve all non-sanitizer flags.
func appendNativeTestFlags(flags []string, mode string, extra []string) []string {
	for _, flag := range extra {
		if mode == "lsan" && flag == "-fsanitize=float-cast-overflow" {
			continue
		}
		flags = append(flags, flag)
	}
	return flags
}

// A runtime control must succeed before workload exits can provide leak
// evidence. Keep unsupported-runtime handling separate from compiler failures.
func requireLSanRuntime(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	source := filepath.Join(dir, "control.cpp")
	control := filepath.Join(dir, "control")
	code := `#include <cstdlib>
__attribute__((noinline)) void leak(){void* p=std::malloc(32);asm volatile(""::"r"(p):"memory");}
int main(){leak();}`
	if err := os.WriteFile(source, []byte(code), 0600); err != nil {
		t.Fatal(err)
	}
	compiler, err := exec.LookPath("clang++")
	if err != nil {
		t.Skip("clang++ unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, compiler, "-fsanitize=leak", "-fno-pie", "-no-pie", source, "-o", control).CombinedOutput(); err != nil {
		t.Fatalf("control build: %v %s", err, out)
	}
	command := exec.CommandContext(ctx, control)
	command.Env = append(os.Environ(), "LSAN_OPTIONS=exitcode=23")
	out, err := command.CombinedOutput()
	if strings.Contains(string(out), "LeakSanitizer has encountered a fatal error") && strings.Contains(string(out), "LeakSanitizer does not work under ptrace") {
		t.Skip("LSan runtime positive control unavailable (ptrace diagnostic); no leak-free evidence")
	}
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 23 || !strings.Contains(string(out), "32 byte(s) leaked") {
		t.Fatalf("positive control failed: %v %s", err, out)
	}
	t.Log("LSan positive control detected 32 leaked bytes")
}

func TestCPPFrontendLSan(t *testing.T) {
	t.Setenv("LSAN_OPTIONS", "exitcode=23")
	requireLSanRuntime(t)
	binary := buildFrontend(t, "-fsanitize=leak", "-fno-pie", "-no-pie")
	checkLibraryMemory(t, binary)
	checkTargetWidthMemory(t, binary)
	for i, input := range append(frontendMemorySources, `function result():int64{const x:int64=1;x=2;return x;}`) {
		data, diagnostic, err := invoke(t, binary, input)
		if strings.Contains(diagnostic, "ERROR: LeakSanitizer") || strings.Contains(diagnostic, "FATAL") {
			t.Fatal(diagnostic)
		}
		if i < len(frontendMemorySources) && err != nil || i == len(frontendMemorySources) && (err == nil || len(data) != 0) {
			t.Fatalf("unexpected exit: %v %s", err, diagnostic)
		}
	}
}
