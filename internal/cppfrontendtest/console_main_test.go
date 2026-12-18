package cppfrontendtest

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendConsoleMain(t *testing.T) {
	const fixture = "testdata/console_main"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	m := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	checkSourceEntry(t, m, "main", kir.TypeVoid)
	cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	reference := fixture + "_reference.cpp"
	checkNativeOwnerKoichiro(t, reference)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	binary := filepath.Join(t.TempDir(), "reference")
	if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", reference, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("build handwritten C++: %v\n%s", err, out)
	}
	cmd := exec.CommandContext(ctx, binary)
	var diagnostic bytes.Buffer
	cmd.Stderr = &diagnostic
	stdout, err := cmd.Output()
	if err != nil || string(stdout) != "prompt> こんにちは\n" || diagnostic.String() != "note\n" {
		t.Fatalf("unexpected handwritten C++ streams: %v, stdout %q, stderr %q", err, stdout, diagnostic.String())
	}
	stderr := diagnostic.String()
	checkNativeModes(t, cpp, "", string(stdout), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
	t.Run("FlushFailure", func(t *testing.T) { checkConsoleFlushFailure(t, cpp, binary) })
}

func checkConsoleFlushFailure(t *testing.T, cpp []byte, reference string) {
	t.Helper()
	full, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if os.IsNotExist(err) {
		t.Skip("/dev/full unavailable")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer full.Close()
	dir := t.TempDir()
	source, binary := filepath.Join(dir, "console.cpp"), filepath.Join(dir, "console")
	if err := os.WriteFile(source, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, source)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-O2", source, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("build failure-path fixture: %v\n%s", err, out)
	}
	for _, program := range []string{reference, binary} {
		cmd := exec.CommandContext(ctx, program)
		var diagnostic bytes.Buffer
		cmd.Stdout, cmd.Stderr = full, &diagnostic
		if err := cmd.Run(); err != nil || diagnostic.String() != "stdout flush failed\n" {
			t.Fatalf("buffered failure from %s: %v, stderr %q", program, err, diagnostic.String())
		}
	}
}

func TestCPPFrontendConsoleMainEntrySelection(t *testing.T) {
	for _, test := range []struct {
		name, source, entry string
		result              kir.Type
	}{
		{"void", `function main(): void {}`, "main", kir.TypeVoid},
		{"fallback with const", `const result: int64 = 42; function main(): void { return; }`, "main", kir.TypeVoid},
		{"legacy priority", `function main(): void {} function result(): int64 { return 42; }`, "result", kir.TypeI64},
	} {
		t.Run(test.name, func(t *testing.T) {
			data, diagnostic, err := invoke(t, buildFrontend(t), test.source)
			if err != nil {
				t.Fatalf("frontend: %v %s", err, diagnostic)
			}
			module, err := kir.Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			checkSourceEntry(t, module, test.entry, test.result)
		})
	}
}

func TestCPPFrontendConsoleMainRejections(t *testing.T) {
	for _, test := range []struct{ source, diagnostic string }{
		{`function main(): int64 { return 42; }`, "main entry must return void"},
		{`function main(value: int64): void {}`, "entry must name a zero-argument function"},
		{`function result(): void {}`, "result entry requires a value result"},
		{`import * as console from "std/console"; function main(): void { console.flush(true); }`, "argument count mismatch"},
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": test.source})
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
			Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir",
		}, nil)
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("unexpected diagnostic: %v, want %q", err, test.diagnostic)
		}
	}
}

func checkSourceEntry(t *testing.T, m kir.Module, name string, result kir.Type) {
	t.Helper()
	for _, f := range m.Functions {
		if f.Symbol == m.Entry && f.Name == name && f.Result == result && f.ExportC {
			return
		}
	}
	t.Fatalf("expected entry %s with result %s, got entry symbol %s", name, result, m.Entry)
}
