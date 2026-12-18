// @spatial
// @initcheck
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

func TestCPPFrontendFlatMapChunkStorage(t *testing.T) {
	const fixture = "testdata/flat_map_chunk_storage"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	for _, prefix := range []string{"kir_flatmap", "kir_map"} {
		if !bytes.Contains(cpp, []byte(prefix+"_result = std::move("+prefix+"_chunk); continue;")) ||
			!bytes.Contains(cpp, []byte("std::make_move_iterator("+prefix+"_chunk.begin())")) {
			t.Fatalf("%s does not transfer private chunk storage", prefix)
		}
	}
	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, fixture+"_reference.cpp", reference)
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(""), &diagnostic)
	stderr := diagnostic.String()
	if bytes.Count(output, []byte("\n")) != 14 || bytes.Count(output, []byte("expand ")) != 6 || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}
