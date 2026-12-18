package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendNativeTypeModules(t *testing.T) {
	m := standardTextModule(t, nativeTypeModuleFiles(), "main.kirsrc", sourcecompiler.Options{CPPBindings: enumOperationsCatalog(t)})
	input, want := nativeTypeModuleVectors()
	checkMapNativeModes(t, nativeEnumHarness(t, m), input, want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
	t.Log("33 shared aliases; 64 × 86 observations match handwritten Go; eight enum array/record/callback types and inferred native-owner borrowing/transfers across modules")
}
