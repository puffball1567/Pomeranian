package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendIntegerMapGenerics(t *testing.T) {
	m := standardTextModule(t, integerMapGenericFiles(), "main.kirsrc", sourcecompiler.Options{})
	input, want := integerMapGenericVectors()
	checkMapNativeModes(t, enumMapKeyChecked(nativeEnumHarness(t, m)), input, want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("64 input pairs × 320 observations: eight integer key widths, reusable generic Map operations, integer-constrained fixed/dynamic sorting, dependent defaults, typed function references, reexports, nested snapshots, string/bool/fixed-array values")
}
