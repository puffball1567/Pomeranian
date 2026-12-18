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

func TestCPPFrontendConcatFusion(t *testing.T) {
	const fixture = "testdata/concat_fusion"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	if fixed, owning := bytes.Count(cpp, []byte("std::size_t kir_concat_offset = 0;")),
		bytes.Count(cpp, []byte("kir_dynamic_concat_reserve(kir_concat_result")); fixed != 2 || owning != 2 {
		t.Fatalf("expected two results of each concat family, got %d fixed and %d owning", fixed, owning)
	}

	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, fixture+"_reference.cpp", reference)
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(""), &diagnostic)
	const expected = "fixed 1\nfixed 2\nfixed 3\n3 1 2 3\nowning 4\nowning 5\n" +
		"4 long-fixed-prefix-0123456789 long-saved-word-0123456789 long-produced-string-0123456789-5 long-owning-tail-0123456789 long-saved-word-0123456789\n" +
		"3 1 12 123 123\n6 10 9 11 10 9 12\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}
