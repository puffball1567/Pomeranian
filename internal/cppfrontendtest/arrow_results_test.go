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

func TestCPPFrontendArrowResultInference(t *testing.T) {
	const fixture = "testdata/arrow_results"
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
	const expected = "42 42 42 43 42\n42\narrow result with independent storage\n60 61\n42 42 42\n2 0\nvalue 42\nvoid 42\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendArrowResultInferenceRejections(t *testing.T) {
	for _, test := range []struct{ body, diagnostic string }{
		{`let base = 41; const fn = (value:int64) => base + value;`, "initialized const"},
		{`const fn = (value:int64) => value + base; const base = 41;`, "initialized const"},
		{`const fn:(value:int64)=>boolean = (value:int64) => value;`, "return type mismatch"},
		{`const fn = (value:int64) => value % 1.0;`, "operand type mismatch"},
	} {
		source := `function result():int64{` + test.body + `return 0;}`
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(source))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.body, err, test.diagnostic)
		}
	}
}
