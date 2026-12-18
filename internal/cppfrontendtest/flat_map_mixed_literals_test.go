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

func TestCPPFrontendFlatMapMixedLiterals(t *testing.T) {
	const fixture = "testdata/flat_map_mixed_literals"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	wantChunks := []kir.Type{
		kir.ArrayType(3, kir.TypeU8),
		kir.DynamicArrayType(kir.TypeU8),
		kir.DynamicArrayType(kir.TypeI8),
		kir.DynamicArrayType(kir.TypeU64),
		kir.DynamicArrayType(kir.TypeF32),
	}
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
				if !callable || len(wantChunks) == 0 || chunk != wantChunks[0] {
					t.Fatalf("unexpected flatMap chunk %s, remaining chunk types %v", chunk, wantChunks)
				}
				element, owning := kir.DynamicArrayInfo(chunk)
				if !owning {
					_, element, _ = kir.ArrayInfo(chunk)
				}
				if value.Type != kir.DynamicArrayType(element) {
					t.Fatalf("expected an owning flatMap result with %s elements, got %s", element, value.Type)
				}
				wantChunks = wantChunks[1:]
			case "array-flat":
				if value.Type != kir.ArrayType(4, kir.TypeU8) {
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
	const expected = "byte 0\nbyte 1\n6 41 10 42 41 11 42\n3 7 9 8\n4 31 3 31 4\n2 -128 -9 1\n2 18446744073709551615 10\n3 true true true\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendFlatMapMixedLiteralsRejections(t *testing.T) {
	const prefix = `function noop(value: int64): void {}
function result(): int64 {
  const xs: Array<int64> = [1];
  const byte: uint8 = 4;`
	for _, test := range []struct{ statement, diagnostic string }{
		{`const out = xs.flatMap(v => [256, byte]);`, "u8 literal out of range"},
		{`const out = xs.flatMap(v => [1, byte, int64(v)]);`, "array element type mismatch"},
		{`const out = xs.flatMap(v => [2.5, byte]);`, "array element type mismatch"},
		{`const out = xs.flatMap(v => [1, noop(v)]);`, "void call cannot be used as an argument or operand"},
		{`const out = [1, byte];`, "array element type mismatch"},
	} {
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"},
			strings.NewReader(prefix+test.statement+`return 0;}`))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.statement, err, test.diagnostic)
		}
	}
}
