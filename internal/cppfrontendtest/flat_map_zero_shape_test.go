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

func TestCPPFrontendFlatMapZeroShape(t *testing.T) {
	const fixture = "testdata/flat_map_zero_shape"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	wantChunks := []kir.Type{kir.ArrayType(0, kir.TypeString), kir.DynamicArrayType(kir.TypeU8), kir.ArrayType(0, kir.TypeU8)}
	wantFixed := []kir.Type{kir.ArrayType(2, kir.TypeU8), kir.ArrayType(0, kir.TypeU8)}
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
					t.Fatalf("unexpected flatMap chunk %s, remaining types %v", chunk, wantChunks)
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
	const expected = "choose 0\nchoose 1\nbyte 1\n2 7 7\nbyte 1\n0\ntext 1\n0\nowning 1\n2 9 9\nbyte 1\n0 1\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendFlatMapZeroShapeRejections(t *testing.T) {
	const prefix = `function result(): int64 {
  const xs: Array<int64> = [1];
  const small: [0]uint8 = [];
  const wide: [0]uint16 = [];`
	for _, test := range []struct{ statement, diagnostic string }{
		{`const out = xs.flatMap(v => v > 0 ? [] : concat([], []));`, "empty flatMap chunk needs another return with a known array element type"},
		{`const out = xs.flatMap(v => v > 0 ? small : wide);`, "conditional expression branch type mismatch"},
		{`const out = xs.flatMap(v => { if (v > 0) { return [] } if (v === 0) { return small } return wide; });`, "inconsistent arrow return types"},
		{`const out = xs.flatMap(v => (v > 0 ? [] : small).concat([256]));`, "u8 literal out of range"},
		{`const out = true ? [] : small;`, "empty array requires an explicit type"},
	} {
		got, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"},
			strings.NewReader(prefix+test.statement+`return 0;}`))
		if len(got) != 0 || err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: emitted %d bytes, got %v, want %q", test.statement, len(got), err, test.diagnostic)
		}
	}
}
