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

func TestCPPFrontendFixedFlatMapCallbacks(t *testing.T) {
	const fixture = "testdata/fixed_flat_map_callbacks"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	operations := map[string]int{}
	for _, function := range module.Functions {
		if function.Symbol != module.Entry {
			continue
		}
		for _, statement := range function.Body {
			if statement.Value != nil {
				operations[statement.Value.Op]++
			}
		}
	}
	for op, count := range map[string]int{"array-flatMap": 8, "borrowed-array-flatMap": 1, "array-flat": 2} {
		if operations[op] != count {
			t.Errorf("%s count is %d, want %d", op, operations[op], count)
		}
	}
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(cpp), "kir_flatmap_result.reserve(4098);") != 1 ||
		strings.Contains(string(cpp), "kir_flatmap_result.reserve(0);") {
		t.Fatal("incorrect fixed chunk reservation")
	}
	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, fixture+"_reference.cpp", reference)
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(""), &diagnostic)
	const expected = "input\nchoose\nitem 3 0\nitem 4 1\n3 5\n4 3 255 5\n2 long string with independent storage tail\n40 1 2\ndiscard 7\n0 0 4 3 4098 8\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendFixedFlatMapCallbacksRejections(t *testing.T) {
	const prefix = `function pair(v: int64): [2]int64 { return [v, v]; }
function indexed(v: int64, i: uint8): [1]int64 { return [v]; }
function result(): int64 { const xs: int64[1] = [1];`
	for _, test := range []struct{ statement, diagnostic string }{
		{`const out: Array<uint8> = flatMap(xs, pair);`, "initializer type mismatch"},
		{`const out: Array<int64> = flatMap(xs, indexed);`, "callback"},
		{`const nullable: (v: int64) => [2]int64 = null; const out: Array<int64> = flatMap(xs, nullable);`, "initializer type mismatch"},
	} {
		source := prefix + test.statement + `return 0;}`
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(source))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.statement, err, test.diagnostic)
		}
	}
}
