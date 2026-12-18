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

func TestCPPFrontendFlatMapSpreadContext(t *testing.T) {
	const fixture = "testdata/flat_map_spread_context"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	wantChunks := []kir.Type{
		kir.ArrayType(3, kir.TypeU8), kir.DynamicArrayType(kir.TypeU8),
		kir.ArrayType(3, kir.TypeU8), kir.DynamicArrayType(kir.TypeU8),
		kir.DynamicArrayType(kir.ArrayType(2049, kir.TypeU8)),
	}
	for _, function := range module.Functions {
		if function.Symbol != module.Entry {
			continue
		}
		for _, statement := range function.Body {
			value := statement.Value
			if value == nil || (value.Op != "array-flatMap" && value.Op != "dynamic-box-flat-map") {
				continue
			}
			_, chunk, callable := kir.FunctionInfo(value.Arguments[1].Type)
			if !callable || len(wantChunks) == 0 || chunk != wantChunks[0] {
				t.Fatalf("unexpected flatMap chunk type %s, remaining types %v", chunk, wantChunks)
			}
			wantChunks = wantChunks[1:]
		}
	}
	if len(wantChunks) != 0 {
		t.Fatalf("missing flatMap operations for %v", wantChunks)
	}
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, fixture+"_reference.cpp", reference)
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(""), &diagnostic)
	const expected = "choose 1\nfixed 1\nchoose 2\n6 42 18 43 8\n8 81 82 83 84\n6 91 92 8\n4098 5 6 6\n2 5 6\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendFlatMapSpreadContextRejections(t *testing.T) {
	for _, test := range []struct{ statement, diagnostic string }{
		{`const out: Array<uint8> = xs.flatMap(v => [256, ...small]);`, "u8 literal out of range"},
		{`const wrong: [1]uint16 = [3]; const out: Array<uint8> = xs.flatMap(v => [1, ...wrong]);`, "concat element type mismatch"},
		{`const wide = repeat(uint8(1), 2049); const out = xs.flatMap(v => [...wide, ...wide]);`, "concat exceeds 4096 elements"},
		{`const wide = repeat(uint8(1), 2049); const out: Array<uint8> = concat(wide, wide);`, "concat exceeds 4096 elements"},
	} {
		const prefix = `function result(): int64 { const xs: Array<int64> = [1]; const small: [1]uint8 = [2];`
		source := prefix + test.statement + `return 0;}`
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(source))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.statement, err, test.diagnostic)
		}
	}
}
