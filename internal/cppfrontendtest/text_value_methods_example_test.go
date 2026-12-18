package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"testing"
)

func testTextValueExample(t *testing.T) {
	data, err := os.ReadFile("../../examples/text-value-methods.kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	m := standardTextModule(t, map[string]string{"main.kirsrc": string(data)}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"})
}
