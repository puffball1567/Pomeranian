package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendClassStaticMappedOverload(t *testing.T) {
	// Fixed-array map supplies the integer callback signature, selecting the
	// exact integer overload without invoking the unrelated boolean overload.
	m := standardTextModule(t, map[string]string{"main.kirsrc": classStaticMappedOverloadSource}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "1\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
