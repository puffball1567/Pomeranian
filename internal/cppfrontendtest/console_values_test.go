package cppfrontendtest

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendConsoleValues(t *testing.T) {
	const fixture = "testdata/console_values"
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
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(""), &diagnostic)
	const expected = "42\ntrue false\n-128 -32768 -2147483648 -9223372036854775808\n255 65535 4294967295 18446744073709551615\n" +
		"float 0.1 1.2345678901234567 -0 inf -inf nan\ngeneric 255\ngeneric 1.25\nraw\x00\xff% 9 ;\nABorder 1 2\n" +
		"saved string writer\nlocal 42\nCDwritten: true\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "warning %s true\nstatus 7 8\n" {
		t.Fatalf("unexpected C++ reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})

	t.Run("WriteFailure", func(t *testing.T) {
		full, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
		if os.IsNotExist(err) {
			t.Skip("/dev/full unavailable")
		}
		if err != nil {
			t.Fatal(err)
		}
		defer full.Close()
		path, generated := filepath.Join(dir, "generated.cpp"), filepath.Join(dir, "generated")
		if err := os.WriteFile(path, cpp, 0600); err != nil {
			t.Fatal(err)
		}
		buildBinaryConsoleFixture(t, path, generated)
		want := runBinaryConsoleFixture(t, reference, strings.NewReader(""), full)
		got := runBinaryConsoleFixture(t, generated, strings.NewReader(""), full)
		if !bytes.Equal(want, got) || string(want) != strings.TrimSuffix(expected, "true\n")+"false\n" {
			t.Fatalf("failed write skipped an operand or returned unexpected status: %q, reference %q", got, want)
		}
	})
}

func TestCPPFrontendConsoleValuesRejections(t *testing.T) {
	for _, test := range []struct{ code, diagnostic string }{
		{`function main():void { console.log([1, 2]); }`, "accepts strings, booleans and numeric scalars"},
		{`function main():void { console.log<int64>(42); }`, "does not take type arguments"},
		{`function main():void { console.log(...[1, 2]); }`, "requires individually supplied arguments"},
		{`function Write<T>(value:T):boolean { return console.print(value); } function main():void {}`, "accepts strings, booleans and numeric scalars"},
		{`function main():void { console.log(` + strings.Repeat("1,", 64) + `1); }`, "expected 1..64 values"},
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": `import * as console from "std/console";` + test.code})
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
			Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir",
		}, nil)
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.code, err, test.diagnostic)
		}
	}
}
