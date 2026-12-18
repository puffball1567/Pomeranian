package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendEnumMapKeys(t *testing.T) {
	m := standardTextModule(t, enumMapKeyFiles(), "main.kirsrc", sourcecompiler.Options{CPPBindings: discoverEnumCatalog(t)})
	input, want := enumMapKeyVectors()
	checkMapNativeModes(t, nativeEnumHarness(t, m), input, want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Log("64 input pairs × 456 observations: eight enum key widths, colliding narrowed keys, checked absence, updates/deletion, sorted snapshots, bulk/entry construction, iteration snapshots, nested maps/records/callbacks and six ordered native calls per input")
}
