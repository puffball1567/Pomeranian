package cppfrontendtest

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendConsoleBytes(t *testing.T) {
	const fixture = "testdata/console_bytes"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	reference := filepath.Join(dir, "reference")
	buildBinaryConsoleFixture(t, fixture+"_reference.cpp", reference)
	block := make([]byte, 9000)
	for i := range block {
		block[i] = byte(i)
	}
	input := "Z\x01\x02\x03\x04\x05line\x00\xff\n" + string(block) + "\x00\xff\x01T"
	var diagnostics bytes.Buffer
	want := runBinaryConsoleFixture(t, reference, strings.NewReader(input), &diagnostics)
	const prefix = "10 0\n1 0\n00 0\n1 0\n10 90\n10 2\n\x01\x021 2\n10 3\n\x03\x04\x051 3\n10 6c696e6500ff\n10 9000\n"
	const suffix = "1 9000\n10 4\n\x00\xff\x01T1 4\n01 0\n1 0\n10 0\n1 0\n1 4\n"
	stderr := diagnostics.String()
	if string(want) != prefix+string(block)+suffix || stderr != "\x00\xff\n\r" {
		t.Fatal("handwritten reference did not emit the expected binary transcript")
	}
	checkNativeModes(t, cpp, input, string(want), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
	t.Run("StreamErrors", func(t *testing.T) {
		checkBinaryConsoleStreamErrors(t, cpp, reference, input)
	})
}

func checkBinaryConsoleStreamErrors(t *testing.T, cpp []byte, reference, input string) {
	t.Helper()
	dir := t.TempDir()
	path, binary := filepath.Join(dir, "console.cpp"), filepath.Join(dir, "console")
	if err := os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	buildBinaryConsoleFixture(t, path, binary)
	badInput, err := os.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer badInput.Close()
	var referenceError, generatedError bytes.Buffer
	want := runBinaryConsoleFixture(t, reference, badInput, &referenceError)
	got := runBinaryConsoleFixture(t, binary, badInput, &generatedError)
	if !bytes.Equal(got, want) || referenceError.String() != "\x00\xff\n\r" || !bytes.Equal(referenceError.Bytes(), generatedError.Bytes()) ||
		bytes.Contains(want, []byte("01 0\n")) {
		t.Fatalf("read error lost or reported as EOF: %q, reference %q", got, want)
	}

	full, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if os.IsNotExist(err) {
		t.Skip("/dev/full unavailable")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer full.Close()
	want = runBinaryConsoleFixture(t, reference, strings.NewReader(input), full)
	got = runBinaryConsoleFixture(t, binary, strings.NewReader(input), full)
	if !bytes.Equal(got, want) || !bytes.HasSuffix(want, []byte("0 0\n")) {
		t.Fatal("stderr write error or accepted-byte count differs from reference")
	}
}

func buildBinaryConsoleFixture(t *testing.T, source, binary string) {
	t.Helper()
	checkNativeOwnerKoichiro(t, source)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if output, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", source, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("build binary I/O fixture: %v\n%s", err, output)
	}
}

func runBinaryConsoleFixture(t *testing.T, binary string, input io.Reader, stderr io.Writer) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary)
	cmd.Stdin, cmd.Stderr = input, stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("run binary I/O fixture: %v", err)
	}
	return out
}

func TestCPPFrontendConsoleBytesRejections(t *testing.T) {
	for _, test := range []struct{ expression, diagnostic string }{
		{`console.readBytes()`, "argument count mismatch"},
		{`console.readBytes(false)`, "call argument type mismatch"},
		{`console.writeBytes("text")`, "call argument type mismatch"},
		{`const bytes: Array<int8> = [1]; console.writeErrorBytes(bytes)`, "call argument type mismatch"},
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
