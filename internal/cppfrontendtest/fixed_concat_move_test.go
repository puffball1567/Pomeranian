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

func TestCPPFrontendFixedConcatMove(t *testing.T) {
	const fixture = "testdata/fixed_concat_move"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	if moves, borrows := bytes.Count(cpp, []byte("std::move(kir_concat_arg")),
		bytes.Count(cpp, []byte("const auto& kir_concat_arg")); moves != 5 || borrows != 2 {
		t.Fatalf("expected five private move sites and two borrowed operands, got %d moves and %d borrows", moves, borrows)
	}

	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, fixture+"_reference.cpp", reference)
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(""), &diagnostic)
	const expected = "part 1\npart 2\n" +
		"4 saved-first-012345678901234567890 saved-second-012345678901234567890 produced-012345678901234567890-1 produced-012345678901234567890-2 saved-first-012345678901234567890\n" +
		"4 replacement saved-first-012345678901234567890 saved-first-012345678901234567890\n" +
		"empty 3\npart 4\n1 produced-012345678901234567890-4\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}
