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

func TestCPPFrontendFlatMapInferredChunks(t *testing.T) {
	const fixture = "testdata/flat_map_inferred_chunks"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	bytesChunk := kir.DynamicArrayType(kir.TypeU8)
	intChunk := kir.DynamicArrayType(kir.TypeI64)
	wantChunks := []kir.Type{bytesChunk, intChunk, intChunk, bytesChunk, intChunk, kir.DynamicArrayType(kir.TypeString)}
	fixed := 0
	for _, function := range module.Functions {
		if function.Symbol != module.Entry {
			continue
		}
		for _, statement := range function.Body {
			value := statement.Value
			if value == nil {
				continue
			}
			switch value.Op {
			case "array-flatMap", "dynamic-box-flat-map":
				_, chunk, callable := kir.FunctionInfo(value.Arguments[1].Type)
				if !callable || len(wantChunks) == 0 || chunk != wantChunks[0] || value.Type != chunk {
					t.Fatalf("unexpected flatMap chunk %s or result %s, remaining types %v", chunk, value.Type, wantChunks)
				}
				wantChunks = wantChunks[1:]
			case "array-flat":
				if value.Type != kir.ArrayType(2, kir.TypeI64) {
					t.Fatalf("unexpected fixed result %s", value.Type)
				}
				fixed++
			}
		}
	}
	if len(wantChunks) != 0 || fixed != 1 {
		t.Fatalf("missing flatMap operations: remaining chunks %v, fixed results %d", wantChunks, fixed)
	}
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, fixture+"_reference.cpp", reference)
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(""), &diagnostic)
	const expected = "decide 0\ndecide 1\nfixed 1\ndecide 2\n8 7 41 9\n2 1 2\n2 7 8\n5 9 7 9 3\n5 0 1 3\n2 0 2\n3 first payload with independent storage last payload with independent storage\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendFlatMapInferredChunksRejections(t *testing.T) {
	const prefix = `function result(): int64 {
  const xs: Array<int64> = [1];
  const narrow: [1]uint8 = [3];
  const wide: Array<uint16> = [4];`
	for _, test := range []struct{ statement, diagnostic string }{
		{`const out = xs.flatMap(v => v > 0 ? [] : []);`, "empty flatMap chunk needs another return with a known array element type"},
		{`const out = xs.flatMap(v => { if (v > 0) { return [] } return 1; });`, "empty flatMap chunk needs another return with a known array element type"},
		{`const out = xs.flatMap(v => v > 0 ? narrow : [int64(7)]);`, "conditional expression branch type mismatch"},
		{`const out = xs.flatMap(v => { if (v > 0) { return narrow; } return wide; });`, "inconsistent arrow return types"},
		{`const out = xs.flatMap(v => v ? [] : [v]);`, "conditional expression requires a boolean condition"},
		{`const out = xs.flatMap(v => { if (v > 0) { return [v]; } });`, "may exit without returning"},
		{`const out = true ? [] : [1];`, "empty array requires an explicit type"},
	} {
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"},
			strings.NewReader(prefix+test.statement+`return 0;}`))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.statement, err, test.diagnostic)
		}
	}
}
