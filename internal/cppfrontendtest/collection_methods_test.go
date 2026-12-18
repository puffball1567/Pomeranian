package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"testing"
)

func collectionMethodInclude(t *testing.T) string {
	t.Helper()
	p, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}
	return "-I" + p
}

func collectionMethodHarness(t *testing.T, m kir.Module, name, loop string) []byte {
	t.Helper()
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == name {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing function", name)
	}
	return append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){%s{%s(x,y);std::cout<<'\\n';}}", loop, symbol))...)
}

func TestCPPFrontendCollectionMethods(t *testing.T) {
	buildFrontend(t)
	t.Log("frontend build complete")
	inputs := t.Run("Inputs", testCollectionMethodInputs)
	arrays := t.Run("Arrays", func(t *testing.T) {
		v := collectionToken(int64(1))
		n := len(collectionMethodObserved(v, v, 0))
		checkSavedRestValueMatrix(t, collectionMethodFiles(), n, collectionMethodObserved)
	})
	strings := t.Run("Strings", testCollectionMethodStrings)
	effects := t.Run("Effects", testCollectionMethodEffects)
	if !inputs || !arrays || !strings || !effects {
		return
	}
	if !t.Run("Library", testCollectionMethodLibrary) {
		return
	}
	t.Run("Example", func(t *testing.T) {
		source, err := os.ReadFile("../../examples/collection-methods.kirsrc")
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
		t.Run("SavedFunctions", testSavedRestFunctionInputs)
		t.Run("Extensions", testModuleExtensionInputs)
		t.Run("Optional", testOptionalSourceInputs)
	})
	t.Run("CompilerMemory", func(t *testing.T) {
		inputs := collectionMethodCompilerInputs(t)
		checkFrontendModuleMemoryCases(t, inputs)
		t.Logf("%d collection method graphs", len(inputs))
	})
}
