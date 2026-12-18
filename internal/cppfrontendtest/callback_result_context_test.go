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

func TestCPPFrontendCallbackResultContext(t *testing.T) {
	const fixture = "testdata/callback_result_context"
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
	const expected = "42 7 12 13 42\ncaptured string with independent storage 0\nfactory result with independent storage 0 0 1\n500 true\neffect 42\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendCallbackResultContextRejections(t *testing.T) {
	for _, test := range []struct{ statement, diagnostic string }{
		{`const fn: (value: uint8) => uint8 = (value: uint8) => 256;`, "u8 literal out of range"},
		{`const fn: (value: uint8) => uint8 = (value: int64) => 42;`, "arrow parameter type"},
		{`const fn: (value: uint8) => uint8 = () => 42;`, "arrow parameter count"},
		{`const fn: (value: uint8) => uint8 = (value: uint8) => { if (value > 0) { return 42; } };`, "may exit without returning"},
		{`const fn: () => uint8 = (): int64 => 42;`, "initializer type mismatch"},
		{`const fn: () => void = () => 42;`, "call statement requires calls"},
	} {
		source := `function result(): int64 {` + test.statement + `return 0;}`
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(source))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.statement, err, test.diagnostic)
		}
	}
}
