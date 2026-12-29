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

func TestCPPFrontendFlatMapNumericInference(t *testing.T) {
	const fixture = "testdata/flat_map_numeric_inference"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	// Chunks of contextless integer literals have the C++ literal type int.
	wantElements := []kir.Type{kir.TypeU8, kir.TypeI8, kir.TypeU64, kir.TypeF32, kir.TypeI32}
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
				element, owning := kir.DynamicArrayInfo(chunk)
				if !callable || !owning || len(wantElements) == 0 || element != wantElements[0] || value.Type != chunk {
					t.Fatalf("unexpected flatMap chunk %s or result %s, remaining types %v", chunk, value.Type, wantElements)
				}
				wantElements = wantElements[1:]
			case "array-flat":
				if value.Type != kir.ArrayType(2, kir.TypeU8) {
					t.Fatalf("unexpected fixed result %s", value.Type)
				}
				fixed++
			}
		}
	}
	if len(wantElements) != 0 || fixed != 1 {
		t.Fatalf("missing flatMap operations: remaining element types %v, fixed results %d", wantElements, fixed)
	}
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, fixture+"_reference.cpp", reference)
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(""), &diagnostic)
	const expected = "4 5 6 7 4\n2 5 4\n2 -128 -9 3\n2 18446744073709551615 10\n3 true true true\n5 44 46\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendFlatMapNumericInferenceRejections(t *testing.T) {
	const prefix = `function result(): int64 {
  const xs: Array<int64> = [1];
  const narrow: [1]uint8 = [3];
  const signed: [1]int8 = [-3];
  const wide: Array<uint16> = [4];`
	for _, test := range []struct{ statement, diagnostic string }{
		{`const out = xs.flatMap(v => v > 0 ? [256] : narrow);`, "u8 literal out of range"},
		{`const out = xs.flatMap(v => { if (v > 0) { return [-129]; } return signed; });`, "i8 literal out of range"},
		{`const out = xs.flatMap(v => v > 0 ? [2.5] : narrow);`, "array element type mismatch"},
		{`const out = xs.flatMap(v => v > 0 ? [int64(7)] : narrow);`, "conditional expression branch type mismatch"},
		{`const out = xs.flatMap(v => { if (v > 0) { return narrow; } return wide; });`, "inconsistent arrow return types"},
		{`const out = xs.flatMap(v => [18446744073709551616]);`, "exceeds uint64 magnitude"},
		{`const out = true ? [7] : narrow;`, "conditional expression branch type mismatch"},
	} {
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"},
			strings.NewReader(prefix+test.statement+`return 0;}`))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.statement, err, test.diagnostic)
		}
	}
}
