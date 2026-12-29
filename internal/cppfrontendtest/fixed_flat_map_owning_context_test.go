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

func TestCPPFrontendFixedFlatMapOwningContext(t *testing.T) {
	const fixture = "testdata/fixed_flat_map_owning_context"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	chunks := []kir.Type{kir.DynamicArrayType(kir.TypeU8), kir.ArrayType(1, kir.TypeU8), kir.DynamicArrayType(kir.TypeU8),
		kir.DynamicArrayType(kir.TypeString), kir.ArrayType(2, kir.TypeU8), kir.ArrayType(2, kir.TypeU8)}
	for _, function := range module.Functions {
		if function.Symbol != module.Entry {
			continue
		}
		for _, statement := range function.Body {
			if statement.Value == nil || statement.Value.Op != "array-flatMap" {
				continue
			}
			operands := statement.Value.Arguments
			_, _, fixed := kir.ArrayInfo(operands[0].Type)
			_, chunk, callable := kir.FunctionInfo(operands[1].Type)
			if !fixed || !callable || len(chunks) == 0 || chunk != chunks[0] {
				t.Fatalf("unexpected flatMap input or chunk: %s, %s", operands[0].Type, chunk)
			}
			chunks = chunks[1:]
		}
	}
	if len(chunks) != 0 {
		t.Fatalf("missing direct fixed-input flatMap operations for %v", chunks)
	}
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, fixture+"_reference.cpp", reference)
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(""), &diagnostic)
	const expected = "choose 0\nload 0\nchoose 1\ntake 1\nchoose 2\ntake 2\n5 43 41 42\n3 9 42 43\n3 9 42 43\n6 captured string with independent storage prefix suffix\n0 4098 2\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendFixedFlatMapOwningContextRejections(t *testing.T) {
	for _, test := range []struct{ statement, diagnostic string }{
		{`const out: Array<uint8> = xs.flatMap(v => v ? small : large);`, "conditional expression requires a boolean condition"},
		{`const wrong: [1]uint16 = [1]; const out: Array<uint8> = xs.flatMap(v => v > 0 ? wrong : large);`, "conditional expression branch type mismatch"},
		{`const out: [1]uint8 = xs.flatMap(v => v > 0 ? small : large);`, "conditional expression branch type mismatch"},
		{`const out: Array<uint8> = xs.flatMap((v: int64): Array<uint8> => v > 0 ? small : large);`, "conditional expression branch type mismatch"},
		{`const out: Array<uint8> = xs.flatMap(v => { if (v > 0) { return small; } });`, "may exit without returning"},
	} {
		const prefix = `function result(): int64 { const xs: int64[1] = [1]; const small: [1]uint8 = [9]; const large: Array<uint8> = [7, 8];`
		source := prefix + test.statement + `return 0;}`
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(source))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.statement, err, test.diagnostic)
		}
	}
}
