package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"testing"
)

func TestCPPFrontendTextHex(t *testing.T) {
	buildFrontend(t)
	inputs := t.Run("Inputs", testTextHexInputs)
	matrix := t.Run("Matrix", func(t *testing.T) {
		rows := textHexInputs()
		checkTextMethodMatrix(t, textHexFiles(), textHexFields, rows, textHexExpected)
		t.Logf("%d rows × 11 full fields × method/stdlib surfaces match handwritten Go, including all 65536 two-byte decoder inputs", len(rows))
	})
	effects := t.Run("Effects", testTextHexEffects)
	library := t.Run("Library", testTextHexLibrary)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/text-hex.kirsrc")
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
	previous := t.Run("PreviousInputs", func(t *testing.T) {
		t.Run("Transforms", testTextTransformInputs)
		t.Run("Snapshots", testSequenceSnapshotInputs)
	})
	if !inputs || !matrix || !effects || !library || !example || !previous {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := textHexCompilerInputs(t)
		checkFrontendModuleMemoryCases(t, cases)
		t.Logf("%d hex module graphs", len(cases))
	})
}
