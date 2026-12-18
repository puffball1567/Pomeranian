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

func TestCPPFrontendInvokedArrowContext(t *testing.T) {
	const fixture = "testdata/invoked_arrow_context"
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
	const expected = "42\n42 1 42\n42 42 42\n42 42 42\ncaptured text with independent storage!\nleft\nright\nbody 42\n42\noptional-arg\noptional 42\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendInvokedArrowContextRejections(t *testing.T) {
	for _, test := range []struct{ statement, diagnostic string }{
		{`const value = (x => x)();`, "immediately invoked arrow argument count mismatch"},
		{`const value = (x => x)(1, 2);`, "immediately invoked arrow argument count mismatch"},
		{`const value = ((x, ...tail:Array<int64>) => x)();`, "immediately invoked arrow argument count mismatch"},
		{`const value = (x => x)(...[1]);`, "spread may only supply rest arguments"},
		{`const value = ((x:uint8, y) => y)(256, 42);`, "out of range"},
		{`const value = (x => x)(note());`, "void call cannot be used as an argument"},
		{`let base = 40; const value = (x => base+x)(2);`, "requires an initialized const"},
		{`const value = (x => x)(null);`, "null requires a contextual function signature"},
	} {
		source := `function note():void{} function result():int64{` + test.statement + `return 0;}`
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(source))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.statement, err, test.diagnostic)
		}
	}
}
