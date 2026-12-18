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

func TestCPPFrontendStandardConsole(t *testing.T) {
	const fixture = "testdata/standard_console"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	exports := map[string]int{}
	for _, f := range module.Functions {
		if strings.HasPrefix(f.Name, "$stdlib_console_") {
			exports[f.Name]++
		}
	}
	for _, name := range []string{"print", "println", "log", "warn", "error"} {
		if exports["$stdlib_console_"+name] != 1 {
			t.Fatal("missing or duplicated console export:", name)
		}
	}

	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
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
	if err != nil || string(stdout) != "Hello, 世界\n\n%s%nA\x00\xffB\nfirst\nsecond\n42\n" || diagnostic.String() != "warning\nerror\n" {
		t.Fatalf("unexpected handwritten C++ output: %v, stdout=%q, stderr=%q", err, stdout, diagnostic.String())
	}
	stderr := diagnostic.String()
	checkNativeModes(t, cpp, "", string(stdout), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendStandardConsoleRejections(t *testing.T) {
	for _, test := range []struct{ code, diagnostic string }{
		{`import { print } from "std/console"; function result():int64{ print({value:42}); return 0; }`, "accepts strings, booleans and numeric scalars"},
		{`import * as console from "std/console"; function result():int64{ console.log(); return 0; }`, "argument count mismatch"},
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": test.code})
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
			Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir",
		}, nil)
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("unexpected diagnostic: %v, want %q", err, test.diagnostic)
		}
	}
}
