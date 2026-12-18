// @spatial
// @initcheck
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

func TestCPPFrontendInvokedArrowResultContext(t *testing.T) {
	const fixture = "testdata/invoked_arrow_result"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, fixture+"_reference.cpp", reference)
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(""), &diagnostic)
	const expected = "argument\n42 44 45 43 46\ncaptured string with independent storage 0 0\n42 500 true\n0\noptional\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendInvokedArrowResultContextRejections(t *testing.T) {
	for _, test := range []struct{ statement, diagnostic string }{
		{`const value: uint8 = (() => 256)();`, "u8 literal out of range"},
		{`const value: uint8 = (x => x)(42);`, "return type mismatch"},
		{`const value: uint8 = (x => { if (x) { return 42; } })(true);`, "may exit without returning"},
		{`const value: uint8 = (() => { return; })();`, "requires a return value"},
		{`const value: uint8 = (() => note())();`, "requires a return value"},
		{`const value: int64 = ((): uint8 => 42)();`, "initializer type mismatch"},
		{`const value: uint8 = (x => 7)?.(1);`, "void call cannot be used as a value"},
	} {
		source := `function note(): void {} function result(): int64 {` + test.statement + `return 0;}`
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(source))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.statement, err, test.diagnostic)
		}
	}
}
