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

func TestCPPFrontendFlatMapSelectContext(t *testing.T) {
	const fixture = "testdata/flat_map_select_context"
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
	const expected = "choose 0\nload 0\nchoose 1\ntake 1\nchoose 2\ntake 2\n5 43 41 42\n3 9 42 43\n3 9 42\n4 9 43 8\ncaptured string with independent storage 3 tail 3\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}

func TestCPPFrontendFlatMapSelectContextEquivalentIR(t *testing.T) {
	for _, test := range []struct{ name, inferred, explicit string }{
		{"fixed", `=> v > 0 ? saved : [42]`, `: [1]uint8 => v > 0 ? saved : [42]`},
		{"owning", `=> v > 0 ? saved : large`, `: Array<uint8> => v > 0 ? [...saved] : large`},
	} {
		t.Run(test.name, func(t *testing.T) {
			const prefix = `function result(): int64 { const xs: Array<int64> = [0, 1]; const saved: [1]uint8 = [9]; const large: Array<uint8> = [7, 8]; const out: Array<uint8> = xs.flatMap((v: int64)`
			const suffix = `); return len(out); }`
			frontend := buildFrontend(t)
			inferred, diagnostic, err := invoke(t, frontend, prefix+test.inferred+suffix)
			if err != nil || diagnostic != "" {
				t.Fatalf("inferred chunk: %v %s", err, diagnostic)
			}
			explicit, diagnostic, err := invoke(t, frontend, prefix+test.explicit+suffix)
			if err != nil || diagnostic != "" {
				t.Fatalf("explicit chunk: %v %s", err, diagnostic)
			}
			if !bytes.Equal(inferred, explicit) {
				t.Fatal("inferred chunk differs from explicit KIR")
			}
		})
	}
}

func TestCPPFrontendFlatMapSelectContextRejections(t *testing.T) {
	for _, test := range []struct{ statement, diagnostic string }{
		{`const out: Array<uint8> = xs.flatMap(v => v ? small : large);`, "conditional expression requires a boolean condition"},
		{`const wrong: [1]uint16 = [1]; const out: Array<uint8> = xs.flatMap(v => v > 0 ? wrong : large);`, "conditional expression branch type mismatch"},
		{`const out: Array<uint8> = xs.flatMap((v: int64): Array<uint8> => v > 0 ? small : large);`, "conditional expression branch type mismatch"},
		{`const out: Array<uint8> = xs.flatMap(v => v > 0 ? small : 42);`, "conditional expression branch type mismatch"},
		{`const out: Array<uint8> = xs.flatMap(v => v > 0 ? small : [256]);`, "u8 literal out of range"},
		{`const out: Array<uint8> = true ? small : large;`, "conditional expression branch type mismatch"},
	} {
		const prefix = `function result(): int64 { const xs: Array<int64> = [1]; const small: [1]uint8 = [9]; const large: Array<uint8> = [7, 8];`
		source := prefix + test.statement + `return 0;}`
		_, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(source))
		if err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Fatalf("%s: got %v, want %q", test.statement, err, test.diagnostic)
		}
	}
}
