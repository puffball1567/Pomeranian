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

func TestCPPFrontendFlatMapInferredConcat(t *testing.T) {
	const fixture = "testdata/flat_map_inferred_concat"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	wantChunks := []kir.Type{kir.ArrayType(3, kir.TypeU8), kir.ArrayType(4, kir.TypeU8),
		kir.ArrayType(2, kir.TypeU8), kir.DynamicArrayType(kir.TypeU16), kir.ArrayType(1, kir.TypeU64),
		kir.DynamicArrayType(kir.TypeU8)}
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
			case "array-flatMap":
				_, chunk, callable := kir.FunctionInfo(value.Arguments[1].Type)
				if !callable || len(wantChunks) == 0 || chunk != wantChunks[0] {
					t.Fatalf("unexpected flatMap chunk %s, remaining chunk types %v", chunk, wantChunks)
				}
				wantChunks = wantChunks[1:]
			case "array-flat":
				if value.Type != kir.ArrayType(4, kir.TypeU8) {
					t.Fatalf("unexpected fixed flatMap result %s", value.Type)
				}
				fixed++
			}
		}
	}
	if len(wantChunks) != 0 || fixed != 1 {
		t.Fatalf("missing flatMap operations for chunks %v, fixed results %d", wantChunks, fixed)
	}
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, fixture+"_reference.cpp", reference)
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(""), &diagnostic)
	const expected = "fixed 0\nfixed 1\n6 41 10 42 41 11 42\n8 50 51 7 52\n4 61 7\nchoose 0\nowning 0\nchoose 1\n6 71 72 300 71 73 9\n4 31 3 31 4\n2 18446744073709551615 10\n4097 2 5\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendFlatMapInferredConcatDeclaredFunction(t *testing.T) {
	const source = `function concat(first: [1]int64, second: [1]uint8): [1]uint8 {
  return [uint8(uint8(first[0]) + second[0])];
}
function result(): int64 {
  const input: Array<int64> = [0];
  const bytes: [1]uint8 = [7];
  const out = input.flatMap(v => concat([2], bytes));
  return int64(out.at(0).value);
}`
	module := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
	for _, function := range module.Functions {
		for _, statement := range function.Body {
			value := statement.Value
			if value != nil && value.Op == "call" && value.Type == kir.ArrayType(1, kir.TypeU8) &&
				len(value.Arguments) == 2 && value.Arguments[0].Type == kir.ArrayType(1, kir.TypeI64) {
				return
			}
		}
	}
	t.Fatal("declared concat did not retain its ordinary parameter types")
}

func TestCPPFrontendFlatMapInferredConcatRejections(t *testing.T) {
	const prefix = `function result(): int64 {
  const xs: Array<int64> = [1];
  const small: [1]uint8 = [3];
  const wide: [1]uint16 = [4];`
	for _, test := range []struct{ statement, diagnostic string }{
		{`const out = xs.flatMap(v => concat([256], small));`, "u8 literal out of range"},
		{`const out = xs.flatMap(v => concat([1], small, wide));`, "concat element type mismatch"},
		{`const out = xs.flatMap(v => concat([1]));`, "concat requires 2..64 fixed arrays"},
		{`const out = xs.flatMap(v => concat([1], v ? small : small));`, "conditional expression requires a boolean condition"},
		{`const out = [0, ...concat([1], small)];`, "concat element type mismatch"},
	} {
		got, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"},
			strings.NewReader(prefix+test.statement+`return 0;}`))
		if len(got) != 0 || err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: emitted %d bytes, got %v, want %q", test.statement, len(got), err, test.diagnostic)
		}
	}
}
