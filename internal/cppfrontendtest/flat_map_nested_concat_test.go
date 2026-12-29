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

func TestCPPFrontendFlatMapNestedConcat(t *testing.T) {
	const fixture = "testdata/flat_map_nested_concat"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	owning := kir.DynamicArrayType(kir.TypeU8)
	wantChunks := []kir.Type{kir.ArrayType(5, kir.TypeU8), owning, kir.ArrayType(5, kir.TypeU8), owning, owning}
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
	const expected = "10 30 31 8 32\nchoose 0\ntake 0\nchoose 1\n8 40 41 18 42 10\n10 50 52 8 53\n8 60 61 8 9 10\n4099 70 5 6 6\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendFlatMapNestedConcatDeclaredReceiver(t *testing.T) {
	const source = `function concat(this: [1]int64, value: int64): [1]uint8 {
  return [uint8(this[0] + value)];
}
function result(): int64 {
  const xs: Array<int64> = [1, 2];
  const out: Array<uint8> = xs.flatMap(value => [int64(90)].concat(value));
  return len(out);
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
	t.Fatal("declared concat receiver did not retain its ordinary literal type")
}

func TestCPPFrontendFlatMapNestedConcatRejections(t *testing.T) {
	const prefix = `function result(): int64 {
  const xs: Array<int64> = [1];
  const small: [1]uint8 = [2];
  const wrong: [1]uint16 = [3];`
	for _, test := range []struct{ statement, diagnostic string }{
		{`const out: Array<uint8> = xs.flatMap(v => [0, ...concat([256], small)]);`, "u8 literal out of range"},
		{`const out: Array<uint8> = xs.flatMap(v => concat([0], v > 0 ? wrong : small));`, "conditional expression branch type mismatch"},
		{`const out: Array<uint8> = xs.flatMap(v => concat([0], v ? small : small));`, "conditional expression requires a boolean condition"},
		{`const out: Array<uint8> = [1].concat(small);`, "concat element type mismatch"},
	} {
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"},
			strings.NewReader(prefix+test.statement+`return 0;}`))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.statement, err, test.diagnostic)
		}
	}
}
