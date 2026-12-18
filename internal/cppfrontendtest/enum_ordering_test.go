package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendEnumOrdering(t *testing.T) {
	m := standardTextModule(t, enumOrderingFiles(), "main.kirsrc", sourcecompiler.Options{CPPBindings: discoverEnumCatalog(t)})
	input, want := enumOrderingVectors()
	checkMapNativeModes(t, nativeEnumHarness(t, m), input, want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Log("64 inputs × 464 observations: eight native enum widths, default/key/comparator sorting, stable cached keys, independent nested copies, ordered generics and standard clamp/inRange; 12 native effect calls per input")
}
