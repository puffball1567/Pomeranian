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

func TestCPPFrontendArrayArrowResultContext(t *testing.T) {
	const fixture = "testdata/array_arrow_result"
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
	const expected = "7 42 7 500 true\ncapture with independent string storage last 42 43\nseed\nleft 0\nleft 1\nleft 2\nright 1\nright 0\nfixed 1\nfixed 2\nfixed 3\ndynamic 40\ndynamic 41\nbox 41\nbox 42\n42 43 8 9 2 42\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendArrayArrowResultContextRejections(t *testing.T) {
	for _, test := range []struct{ statement, diagnostic string }{
		{`const result: [2]uint8 = map([int64(1), int64(2)], (v: int64) => 256);`, "u8 literal out of range"},
		{`const result: [2]uint8 = map([int64(1), int64(2)], (v: int64): int64 => 42);`, "initializer type mismatch"},
		{`const result = reduce([1, 2], (acc: uint8, v: int64) => v, 0);`, "return type mismatch"},
		{`const result = reduce([1, 2], (acc: uint8, v: int64) => 42, int64(0));`, "reduce requires"},
		{`forEach([int64(1), int64(2)], (v: int64) => 42);`, "call statement requires calls"},
		{`const result = filter([int64(1), int64(2)], (v: int64) => 42);`, "predicate must return boolean"},
	} {
		source := `function result(): int64 {` + test.statement + `return 0;}`
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(source))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.statement, err, test.diagnostic)
		}
	}
}
