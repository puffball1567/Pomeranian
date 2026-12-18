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

func TestCPPFrontendFlatMapBlockContext(t *testing.T) {
	const fixture = "testdata/flat_map_block_context"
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
	const expected = "take 1\ntake 2\n3 41 42 43\n7 8 9 6 13 0\n0\ncaptured string with independent storage 3 tail 3\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendFlatMapBlockContextEquivalentIR(t *testing.T) {
	for _, test := range []struct{ name, chunk, body string }{
		{"fixed", "[2]uint8", `if (v > 0) { return [41, 42]; } return [7, 8];`},
		{"empty", "[0]uint8", `if (v > 0) { return []; } return [];`},
		{"variable", "Array<uint8>", `if (v > 0) { return [41, 42]; } return [];`},
	} {
		t.Run(test.name, func(t *testing.T) {
			const prefix = `function result(): int64 { const xs: Array<int64> = [0, 1]; const out: Array<uint8> = xs.flatMap((v: int64)`
			suffix := ` => {` + test.body + `}); return len(out); }`
			frontend := buildFrontend(t)
			inferred, diagnostic, err := invoke(t, frontend, prefix+suffix)
			if err != nil || diagnostic != "" {
				t.Fatalf("inferred chunk: %v %s", err, diagnostic)
			}
			explicit, diagnostic, err := invoke(t, frontend, prefix+": "+test.chunk+suffix)
			if err != nil || diagnostic != "" {
				t.Fatalf("explicit chunk: %v %s", err, diagnostic)
			}
			if !bytes.Equal(inferred, explicit) {
				t.Fatalf("inferred chunk differs from explicit %s", test.chunk)
			}
		})
	}
}

func TestCPPFrontendFlatMapBlockContextRejections(t *testing.T) {
	for _, test := range []struct{ statement, diagnostic string }{
		{`const out: Array<uint8> = xs.flatMap(v => { if (v > 0) { return [] } });`, "may exit without returning"},
		{`const out: Array<uint8> = xs.flatMap(v => { if (v > 0) { return [] } return [256] });`, "u8 literal out of range"},
		{`const out: Array<uint8> = xs.flatMap(v => { if (v > 0) { return; } return [7] });`, "inconsistent arrow return types"},
		{`const out: Array<uint8> = xs.flatMap(v => { if (v > 0) { return [7] } return 9 });`, "inconsistent arrow return types"},
		{`const out: Array<uint8> = xs.flatMap((v: int64): [1]uint8 => { if (v > 0) { return [] } return [7] });`, "array literal shape mismatch"},
		{`const out: [2]uint8 = flatMap([1, 2], v => { if (v > 0) { return [] } return [7] });`, "array literal shape mismatch"},
	} {
		source := `function result(): int64 { const xs: Array<int64> = [1];` + test.statement + `return 0;}`
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(source))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.statement, err, test.diagnostic)
		}
	}
}
