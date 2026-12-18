package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"testing"
)

func TestCPPFrontendTextTransforms(t *testing.T) {
	buildFrontend(t)
	inputs := t.Run("Inputs", testTextTransformInputs)
	matrix := t.Run("Matrix", func(t *testing.T) {
		rows := textTransformInputs()
		checkTextMethodMatrix(t, textTransformFiles(), textTransformFields, rows, textTransformExpected)
		t.Logf("%d input/separator rows × 16 full fields × two implementations match handwritten Go, including 256 exhaustive byte cases", len(rows))
	})
	effects := t.Run("Effects", testTextTransformEffects)
	library := t.Run("Library", testTextTransformLibrary)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/text-transforms.kirsrc")
		if err != nil {
			t.Fatal(err)
		}
		m := standardTextModule(t, map[string]string{"main.kirsrc": string(data)}, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, cpp, "", "42\n", []string{"O2", "asan", "valgrind"})
	})
	previousMatrix := t.Run("PreviousMatrix", testTextValueMatrix)
	previousInputs := t.Run("PreviousInputs", testTextValueInputs)
	if !inputs || !matrix || !effects || !library || !example || !previousMatrix || !previousInputs {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		inputs := textTransformCompilerInputs(t)
		checkFrontendModuleMemoryCases(t, inputs)
		t.Logf("%d text-transform graphs", len(inputs))
	})
}
