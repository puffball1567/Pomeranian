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

func TestCPPFrontendBlockArrowResultInference(t *testing.T) {
	const fixture = "testdata/block_arrow_results"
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
	const expected = "36 39 42\n42 42\n11 22 33\n42 42 42\n42 42\nblock result with independent storage fallback\nvoid 42\n42 43\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendBlockArrowResultInferenceRejections(t *testing.T) {
	for _, test := range []struct{ body, diagnostic string }{
		{`if (value > 0) { return value; } return true;`, "inconsistent arrow return types"},
		{`if (value > 0) { return 1 as uint8; } return 0;`, "inconsistent arrow return types"},
		{`if (value > 0) { return 0; } return 1 as uint8;`, "inconsistent arrow return types"},
		{`if (value > 0) { return; } return value;`, "inconsistent arrow return types"},
		{`if (value > 0) { return value; } return;`, "inconsistent arrow return types"},
		{`if (value > 0) { return value; }`, "may exit without returning"},
		{`while (value > 0) { return value; }`, "may exit without returning"},
		{`switch (value) { case 0: return value; }`, "may exit without returning"},
		{`return note();`, "void call cannot be used as a value"},
	} {
		source := `function note():void {} function result():int64{const f=(value:int64)=>{` + test.body + `};return 0;}`
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(source))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.body, err, test.diagnostic)
		}
	}
}
