package cppfrontendtest

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendNestedStringMove(t *testing.T) {
	const fixture = "testdata/nested_string_move"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	for _, check := range []struct {
		fragment string
		count    int
	}{
		{"std::size_t kir_concat_offset = 0;", 2},
		{"std::move(kir_concat_arg", 5},
		{"std::move(kir_flat_value)", 3},
		{"std::make_move_iterator(kir_flat_row.begin())", 1},
		{"const auto& kir_flat_input", 1},
	} {
		if got := bytes.Count(cpp, []byte(check.fragment)); got != check.count {
			t.Fatalf("generated %q %d times, want %d", check.fragment, got, check.count)
		}
	}

	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, fixture+"_reference.cpp", reference)
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(""), &diagnostic)
	const expected = "tile 0\ntile 1\ntile 2\n" +
		"3 first-012345678901234567890-0 second-012345678901234567890-1 first-012345678901234567890-2 first-012345678901234567890-0\n" +
		"empty 3\ntile 4\n2 first-012345678901234567890-4 second-012345678901234567890-4\n" +
		"owning 5\n2 first-012345678901234567890-5 second-012345678901234567890-5\n" +
		"volume 6\n2 first-012345678901234567890-6 second-012345678901234567890-6\n" +
		"replacement second-012345678901234567890-0 first-012345678901234567890-0\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}
