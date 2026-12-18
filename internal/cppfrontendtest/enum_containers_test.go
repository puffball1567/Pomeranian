package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendEnumContainers(t *testing.T) {
	m := standardTextModule(t, enumContainerFiles(), "main.kirsrc", sourcecompiler.Options{CPPBindings: discoverEnumCatalog(t)})
	input, want := enumContainerVectors()
	checkMapNativeModes(t, nativeEnumHarness(t, m), input, want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Log("64 inputs × 520 observations: eight enum array/map-value families, checked access, copy/snapshot isolation, nested records/callbacks/containers and five ordered native effects")
}
