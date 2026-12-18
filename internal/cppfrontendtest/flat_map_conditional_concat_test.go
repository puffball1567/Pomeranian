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

func TestCPPFrontendFlatMapConditionalConcat(t *testing.T) {
	const fixture = "testdata/flat_map_conditional_concat"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	wantChunks := []kir.Type{kir.ArrayType(3, kir.TypeU8), kir.DynamicArrayType(kir.TypeU16), kir.DynamicArrayType(kir.TypeU8)}
	wantFixed := []kir.Type{kir.ArrayType(4, kir.TypeU8), kir.ArrayType(2, kir.TypeU8)}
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
	const expected = "choose 0\nchoose 1\nfixed 1\n6 81 82 9 11 82 9\nchoose 0\nchoose 1\nowning 1\n3 72 301 72\n4 31 9 32 9\nchoose 0\nchoose 1\n2 4 5\n5 91 9 92 93 9 1\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendFlatMapConditionalConcatRecordReceiver(t *testing.T) {
	const source = `type Picker = { concat: (value: int64) => [1]uint8 };
function First(v: int64): [1]uint8 { return [uint8(v + 10)]; }
function Second(v: int64): [1]uint8 { return [uint8(v + 20)]; }
function result(): int64 {
  const left: Picker = {concat: First};
  const right: Picker = {concat: Second};
  const input: Array<int64> = [0, 1];
  const out = input.flatMap(v => (v === 0 ? left : right).concat(v));
  return int64(out.at(0).value);
}`
	module := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
	for _, function := range module.Functions {
		for _, statement := range function.Body {
			value := statement.Value
			if value != nil && value.Op == "indirect-call" && value.Type == kir.ArrayType(1, kir.TypeU8) &&
				len(value.Arguments) == 2 && value.Arguments[0].Op == "record-field" {
				return
			}
		}
	}
	t.Fatal("conditional record receiver did not resolve to its callable field")
}

func TestCPPFrontendFlatMapConditionalConcatRejections(t *testing.T) {
	const prefix = `function result(): int64 {
  const xs: Array<int64> = [1];
  const small: [1]uint8 = [3];
  const wide: [1]uint16 = [4];`
	for _, test := range []struct{ statement, diagnostic string }{
		{`const out = xs.flatMap(v => (v > 0 ? [256] : small).concat(small));`, "u8 literal out of range"},
		{`const out = xs.flatMap(v => (v > 0 ? small : wide).concat(small));`, "conditional expression branch type mismatch"},
		{`const out = xs.flatMap(v => (v ? [1] : small).concat(small));`, "conditional expression requires a boolean condition"},
		{`const out = xs.flatMap(v => (v > 0 ? [1] : small).concat<uint8>(small));`, "builtin collection methods do not accept explicit type arguments"},
		{`const out = xs.flatMap(v => (v > 0 ? "a" : "b").concat("c"));`, "dynamic flatMap callback must return a fixed or dynamic array"},
		{`const out = (true ? [1] : small).concat(small);`, "conditional expression branch type mismatch"},
	} {
		got, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"},
			strings.NewReader(prefix+test.statement+`return 0;}`))
		if len(got) != 0 || err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: emitted %d bytes, got %v, want %q", test.statement, len(got), err, test.diagnostic)
		}
	}
}
