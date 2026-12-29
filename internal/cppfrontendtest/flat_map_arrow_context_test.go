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

func TestCPPFrontendFlatMapArrowContext(t *testing.T) {
	const fixture = "testdata/flat_map_arrow_context"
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
	const expected = "41 7 42 7 0 0\ndynamic 1\ndynamic 2\n4 42 43\nfixed 2\n1 42 0 9 7 6\ncaptured text with independent storage 2 3 4 6\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendFlatMapArrowContextRejections(t *testing.T) {
	for _, test := range []struct{ statement, diagnostic string }{
		{`const result: [4]uint8 = flatMap([1, 2], v => [7]);`, "array literal shape mismatch"},
		{`const result: [3]uint8 = flatMap([1, 2], v => [7]);`, "initializer type mismatch"},
		{`const result: [2]uint8 = flatMap([int64(1), int64(2)], (v: int64): [1]int64 => [7]);`, "initializer type mismatch"},
		{`const xs: Array<int64> = [1]; const result: Array<uint8> = xs.flatMap(v => [256]);`, "u8 literal out of range"},
		{`const xs: Array<int64> = [1]; const result: Array<uint8> = xs.flatMap(v => 7);`, "must return a fixed or dynamic array"},
		{`const xs: Array<int64> = [1]; const empty: [0]uint16 = []; const result: Array<uint8> = xs.flatMap(v => { if (v > 0) { return empty } return [7] });`, "inconsistent arrow return types"},
	} {
		source := `function result(): int64 {` + test.statement + `return 0;}`
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(source))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.statement, err, test.diagnostic)
		}
	}
}
