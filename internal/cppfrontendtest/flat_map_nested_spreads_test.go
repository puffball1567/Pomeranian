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

func TestCPPFrontendFlatMapNestedSpreads(t *testing.T) {
	const fixture = "testdata/flat_map_nested_spreads"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	wantChunks := []kir.Type{kir.ArrayType(4, kir.TypeU8), kir.DynamicArrayType(kir.TypeU16),
		kir.DynamicArrayType(kir.TypeI8), kir.ArrayType(1, kir.TypeU64)}
	wantFixed := []kir.Type{kir.ArrayType(4, kir.TypeU8), kir.ArrayType(1, kir.TypeI64)}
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
				if !callable || len(wantChunks) == 0 || chunk != wantChunks[0] {
					t.Fatalf("unexpected flatMap chunk %s, remaining chunk types %v", chunk, wantChunks)
				}
				wantChunks = wantChunks[1:]
			case "array-flat":
				if len(wantFixed) == 0 || value.Type != wantFixed[0] {
					t.Fatalf("unexpected fixed flatMap result %s, remaining types %v", value.Type, wantFixed)
				}
				wantFixed = wantFixed[1:]
			}
		}
	}
	if len(wantChunks) != 0 || len(wantFixed) != 0 {
		t.Fatalf("missing flatMap operations for chunks %v, fixed results %v", wantChunks, wantFixed)
	}
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, fixture+"_reference.cpp", reference)
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(""), &diagnostic)
	const expected = "fixed 0\nbyte 0\nfixed 1\nbyte 1\n8 7 8 10 20 7 8 11 21\nowning 0\n4 1 300 2 3\n4 31 3 31 4\n3 -7 -128 -9 3\n2 18446744073709551615 10\n1 4\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendFlatMapNestedSpreadsRejections(t *testing.T) {
	const prefix = `function result(): int64 {
  const xs: Array<int64> = [1];
  const narrow: [1]uint8 = [3];
  const wide: [1]uint16 = [4];`
	for _, test := range []struct{ statement, diagnostic string }{
		{`const out = xs.flatMap(v => [...[256], ...narrow]);`, "u8 literal out of range"},
		{`const out = xs.flatMap(v => [...[1], ...[...narrow, ...wide]]);`, "concat element type mismatch"},
		{`const out = xs.flatMap(v => [...[1, ...v]]);`, "flatMap array spread requires a fixed or owning array"},
		{`const out = xs.flatMap(v => [...[2.5], ...narrow]);`, "array element type mismatch"},
		{`const out = [...[1], ...narrow];`, "concat element type mismatch"},
	} {
		got, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"},
			strings.NewReader(prefix+test.statement+`return 0;}`))
		if len(got) != 0 || err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: emitted %d bytes, got %v, want %q", test.statement, len(got), err, test.diagnostic)
		}
	}
}
