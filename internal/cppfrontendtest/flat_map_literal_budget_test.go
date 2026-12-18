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

func TestCPPFrontendFlatMapLiteralBudget(t *testing.T) {
	const fixture = "testdata/flat_map_literal_budget"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	row := kir.DynamicArrayType(kir.ArrayType(2049, kir.TypeU8))
	deep := kir.TypeU8
	for range 8 {
		deep = kir.ArrayType(1, deep)
	}
	wantChunks := []kir.Type{row, row, row, row, kir.DynamicArrayType(deep), kir.ArrayType(2, kir.ArrayType(2, kir.TypeU8))}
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
	const expected = "4 5 6\nchoose 0\nchoose 1\n3 5 6\n2 5 6 1\n2 6 5\n1 19\n4 2 3\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

const flatMapLiteralBudgetPrefix = `type Row = [2049]uint8;
function result(): int64 {
  const xs: Array<int64> = [1];
  const left: Row = repeat(uint8(5), 2049);
  const right: Row = repeat(uint8(6), 2049);`

func TestCPPFrontendFlatMapLiteralBudgetEquivalentIR(t *testing.T) {
	frontend := buildFrontend(t)
	compile := func(annotation string) []byte {
		source := flatMapLiteralBudgetPrefix + `const out: Array<Row> = xs.flatMap((v: int64)` +
			annotation + ` => [left, right]); return len(out);}`
		ir, diagnostic, err := invoke(t, frontend, source)
		if err != nil || diagnostic != "" {
			t.Fatalf("flatMap literal failed: %v %s", err, diagnostic)
		}
		return ir
	}
	if !bytes.Equal(compile(""), compile(": Array<Row>")) {
		t.Fatal("inferred and explicitly owning chunks emitted different KIR")
	}
}

func TestCPPFrontendFlatMapLiteralBudgetRejections(t *testing.T) {
	for _, test := range []struct{ statement, diagnostic string }{
		{`const out = xs.flatMap(v => [left, right]);`, "array shape exceeds 4096 storage units"},
		{`const out = [left, right];`, "array shape exceeds 4096 storage units"},
		{`const out: Array<Row> = xs.flatMap((v: int64): [2]Row => [left, right]);`, "4096 storage units"},
		{`const out: Array<Row> = xs.flatMap(v => [left, 1]);`, "dynamic array element type mismatch"},
	} {
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"},
			strings.NewReader(flatMapLiteralBudgetPrefix+test.statement+`return 0;}`))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.statement, err, test.diagnostic)
		}
	}
}
