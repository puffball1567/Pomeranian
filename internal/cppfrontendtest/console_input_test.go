package cppfrontendtest

import (
	"context"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendConsoleInput(t *testing.T) {
	const fixture = "testdata/console_input"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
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

	const byteText = "こんにちは\x00\xffz\r"
	prefix := "\x00\xffQ\nabc\n" + strings.Repeat("x", 8192) + "\n" + byteText + "\n" + strings.Repeat("r", 64) + "\n"
	wantPrefix := "000 \n10 0\n10 255\n10 81\n100 \n100 616263\n001 \n100 " + hex.EncodeToString([]byte(byteText)) +
		"\n100 " + strings.Repeat("72", 64) + "\n"
	for _, test := range []struct {
		name, final, want string
		modes             []string
	}{
		{"unterminated", "tail", "100 7461696c\n", []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"}},
		{"overlong-at-eof", strings.Repeat("y", 4097), "001 \n", []string{"O2"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := prefix + test.final
			runCtx, stop := context.WithTimeout(context.Background(), time.Minute)
			defer stop()
			cmd := exec.CommandContext(runCtx, binary)
			cmd.Stdin = strings.NewReader(input)
			want, err := cmd.CombinedOutput()
			if err != nil || string(want) != wantPrefix+test.want+"010 \n01 0\n" {
				t.Fatalf("unexpected reference transcript: %v %q", err, want)
			}
			empty := ""
			checkNativeModes(t, cpp, input, string(want), &empty, test.modes)
		})
	}
	t.Run("ReadError", func(t *testing.T) { checkConsoleReadError(t, cpp, binary) })
}

func checkConsoleReadError(t *testing.T, cpp []byte, reference string) {
	t.Helper()
	dir := t.TempDir()
	input, err := os.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()

	source, binary := filepath.Join(dir, "console.cpp"), filepath.Join(dir, "console")
	if err := os.WriteFile(source, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, source)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-O2", source, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("build read-error fixture: %v\n%s", err, out)
	}
	want := "000 \n" + strings.Repeat("00 0\n", 3) + strings.Repeat("000 \n", 7) + "00 0\n"
	for _, program := range []string{reference, binary} {
		cmd := exec.CommandContext(ctx, program)
		cmd.Stdin = input
		if out, err := cmd.CombinedOutput(); err != nil || string(out) != want {
			t.Fatalf("read error from %s: %v, output %q, want %q", program, err, out, want)
		}
	}
}

func TestCPPFrontendConsoleInputRejections(t *testing.T) {
	for _, test := range []struct{ expression, diagnostic string }{
		{`console.readLine("text")`, "call argument type mismatch"},
		{`console.readLine(1, 2)`, "argument count mismatch"},
		{`console.readByte(1)`, "argument count mismatch"},
	} {
		dir := writeSourceModules(t, map[string]string{
			"main.kirsrc": `import * as console from "std/console"; function main():void{ ` + test.expression + `; }`,
		})
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
			Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir",
		}, nil)
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("unexpected diagnostic: %v, want %q", err, test.diagnostic)
		}
	}
}
