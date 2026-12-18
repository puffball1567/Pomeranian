package cppfrontendtest

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendConsoleReadAll(t *testing.T) {
	const fixture = "testdata/console_read_all"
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
	path, generated := filepath.Join(dir, "generated.cpp"), filepath.Join(dir, "generated")
	if err := os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	buildBinaryConsoleFixture(t, path, generated)
	reference := filepath.Join(dir, "reference")
	buildBinaryConsoleFixture(t, fixture+"_reference.cpp", reference)

	block := strings.Repeat("\x00\xff\r\n", 1024) + "Z"
	for _, test := range []struct{ name, input, output string }{
		{"empty", "B\x10", "10 0\n01 0\n"},
		{"zero-empty", "T\x00", "10 0\n01 0\n"},
		{"zero-overflow", "B\x00am", "01 0\n10 109\n"},
		{"negative", "T\xfeabc", "00 0\n10 97\n"},
		{"short", "B\x10\x00\xff", "10 2\n\x00\xff01 0\n"},
		{"exact", "T\x02\x00\xff", "10 2\n\x00\xff01 0\n"},
		{"overflow", "T\x02abcd", "01 0\n10 100\n"},
		{"multiblock-bytes", "B\xff" + block, "10 4097\n" + block + "01 0\n"},
		{"multiblock-text", "T\xff" + block, "10 4097\n" + block + "01 0\n"},
		{"default-bytes", "b\x00" + block, "10 4097\n" + block + "01 0\n"},
		{"default-text", "t\x00" + block, "10 4097\n" + block + "01 0\n"},
		{"default-overflow", "b\x00" + strings.Repeat("Q", 1048577) + "a", "01 0\n10 97\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			want := runBinaryConsoleFixture(t, reference, strings.NewReader(test.input), io.Discard)
			if !bytes.Equal(want, []byte(test.output)) {
				t.Fatalf("unexpected reference output (%d bytes)", len(want))
			}
			var stderr bytes.Buffer
			got := runBinaryConsoleFixture(t, generated, strings.NewReader(test.input), &stderr)
			if !bytes.Equal(got, want) || stderr.Len() != 0 {
				t.Fatalf("generated output differs from %d-byte reference (got %d bytes, stderr %q)", len(want), len(got), stderr.String())
			}
		})
	}
	t.Run("read-error", func(t *testing.T) {
		badInput, err := os.Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer badInput.Close()
		want := runBinaryConsoleFixture(t, reference, badInput, io.Discard)
		got := runBinaryConsoleFixture(t, generated, badInput, io.Discard)
		if string(want) != "00 0\n00 0\n" || !bytes.Equal(want, got) {
			t.Fatalf("read error: got %q, want %q", got, want)
		}
	})
	t.Run("native-memory", func(t *testing.T) {
		stderr := ""
		checkNativeModes(t, cpp, "T\xff"+block, "10 4097\n"+block+"01 0\n", &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
	})
}

func TestCPPFrontendConsoleReadAllRejectsInvalidLimits(t *testing.T) {
	for _, test := range []struct{ call, diagnostic string }{
		{`readAllBytes(true)`, "call argument type mismatch"},
		{`readAllText(1, 2)`, "argument count mismatch"},
	} {
		source := `import {readAllBytes,readAllText} from "std/console"; function main():void{ ` + test.call + `; }`
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
			Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir",
		}, nil)
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.call, err, test.diagnostic)
		}
	}
}
