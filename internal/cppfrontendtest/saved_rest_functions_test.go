package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"testing"
)

func TestCPPFrontendSavedRestFunctions(t *testing.T) {
	buildFrontend(t)
	t.Log("frontend build complete")
	inputs := t.Run("Inputs", testSavedRestFunctionInputs)
	values := t.Run("Values", func(t *testing.T) {
		checkSavedRestValueMatrix(t, savedRestFunctionFiles(), 35, savedRestFunctionObserved)
	})
	effects := t.Run("Effects", testSavedRestFunctionEffects)
	library := t.Run("Library", testSavedRestFunctionLibrary)
	if !inputs || !values || !effects || !library {
		return
	}
	t.Run("Example", func(t *testing.T) {
		source, err := os.ReadFile("../../examples/saved-rest-functions.kirsrc")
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
	t.Run("SavedMethods", func(t *testing.T) {
		t.Run("Inputs", testSavedRestMethodInputs)
		t.Run("Values", testSavedRestMethodValues)
		t.Run("Effects", testSavedRestMethodEffects)
		t.Run("Library", testSavedRestMethodLibrary)
	})
	t.Run("RelatedInputs", func(t *testing.T) {
		t.Run("Optional", testOptionalSourceInputs)
		t.Run("Defaults", testDefaultAliasRejections)
		t.Run("RestOverloads", testRestOverloadRejections)
		t.Run("GenericRest", testGenericRestRejections)
		t.Run("NestedCopy", testGenericRestNestedCopy)
		t.Run("Variadics", TestCPPFrontendVariadicsRejections)
	})
	t.Run("CompilerMemory", func(t *testing.T) {
		inputs := savedRestFunctionCompilerInputs(t)
		checkFrontendModuleMemoryCases(t, inputs)
		t.Logf("%d saved rest function graphs", len(inputs))
	})
}
