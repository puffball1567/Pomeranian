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

func TestCPPFrontendMapCallbackContext(t *testing.T) {
	const fixture = "testdata/map_callback_context"
	main, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	predicates, err := os.ReadFile(fixture + "_predicates.kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{
		"main.kirsrc": string(main), "predicates.kirsrc": string(predicates),
	}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, fixture+"_reference.cpp", reference)
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(""), &diagnostic)
	const expected = "receiver\n2 2 1 42 12\nrecord with independent storage replacement 12\n2 1 false true\n42 2\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendMapCallbackContextRejections(t *testing.T) {
	for _, test := range []struct{ declarations, body, diagnostic string }{
		{"", `table.filter((value, key, extra) => true);`, "(value[, key]) => boolean"},
		{"", `table.filter((value:uint64, key) => true);`, "arrow parameter type"},
		{"", `table.partition(value => value);`, "return type mismatch"},
		{"", `mapFilter(1, value => true);`, "requires Map<K,V>"},
		{"", `let minimum = 1; table.filter(value => value >= minimum);`, "requires an initialized const"},
		{`function same<T>(value:T,key:T):boolean{return true;}`, `table.filter(same);`, "conflicting type arguments"},
		{`function unused<T>(value:int64):boolean{return value > 0;}`, `table.filter(unused);`, "cannot be inferred"},
		{`function keyed<T extends integer>(value:int64,key:T):boolean{return key > T(0);}`, `table.filter(keyed);`, "does not satisfy its constraint"},
	} {
		source := test.declarations + `function result():int64{const table = new Map<string,int64>();` + test.body + `return 0;}`
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(source))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.body, err, test.diagnostic)
		}
	}
}
