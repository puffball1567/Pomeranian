package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"testing"
)

func TestCPPFrontendCheckedValueMethods(t *testing.T) {
	buildFrontend(t)
	t.Log("frontend build complete")
	inputs := t.Run("Inputs", testCheckedValueMethodInputs)
	arrays := t.Run("Arrays", testCheckedValueMethodArrays)
	maps := t.Run("Maps", testValueMapMethodNative)
	effects := t.Run("Effects", testCheckedValueMethodEffects)
	if !inputs || !arrays || !maps || !effects {
		return
	}
	if !t.Run("Library", testCheckedValueMethodLibrary) {
		return
	}
	t.Run("Example", func(t *testing.T) {
		source, err := os.ReadFile("../../examples/checked-value-methods.kirsrc")
		if err != nil {
			t.Fatal(err)
		}
		m := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"})
	})
	t.Run("RelatedInputs", func(t *testing.T) {
		t.Run("Collections", testCollectionMethodInputs)
		t.Run("MapRanges", testValueMethodMapRangeInputs)
		t.Run("Iteration", testValueMethodIterationInputs)
	})
	t.Run("CompilerMemory", func(t *testing.T) {
		inputs := checkedValueMethodInputs(t)
		checkFrontendModuleMemoryCases(t, inputs)
		t.Logf("%d checked value method graphs", len(inputs))
	})
}
