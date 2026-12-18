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

func TestCPPFrontendArrowParameterContext(t *testing.T) {
	const fixture = "testdata/arrow_context"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, fixture+"_reference.cpp", reference)
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(""), &diagnostic)
	const expected = "0 42 42 42 42\n42 42 42 42\n40 42 42 43\n129 3 2 1\nitem 41\nitem 42\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendArrowParameterContextRejections(t *testing.T) {
	const overloads = `function Use(f:(x:int64)=>int64):int64{return f(1);}
function Use(f:(x:boolean)=>boolean):int64{return f(true)?1:0;}`
	for _, test := range []struct{ declarations, body, diagnostic string }{
		{"", `const f = value => value;`, "need a known callback type"},
		{"", `const f: (x:int64)=>int64 = (x, y) => x;`, "arrow parameter count"},
		{"", `const f: (x:int64,y:int64)=>int64 = (x:uint8, y) => y;`, "arrow parameter type"},
		{"", `const f: (x:int64)=>boolean = x => x;`, "return type mismatch"},
		{"", `const f: (x:int64,y:int64)=>int64 = (x:int64 = 0, y) => y;`, "with defaults require"},
		{"", `let x = 1; const f:(y:int64)=>int64 = y => x+y;`, "requires an initialized const"},
		{"", `const result = map([1, 2], (a, b, c) => a);`, "arrow parameter count"},
		{overloads, `const result = Use(x => x);`, "need a known callback type"},
	} {
		source := test.declarations + `function result():int64{` + test.body + `return 0;}`
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(source))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.body, err, test.diagnostic)
		}
	}
}
