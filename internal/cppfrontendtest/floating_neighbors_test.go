package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"testing"
)

func TestCPPFrontendFloatingNeighbors(t *testing.T) {
	buildFrontend(t)
	inputs := t.Run("Inputs", testFloatingNeighborInputs)
	matrix := t.Run("Matrix", testFloatingNeighborMatrix)
	effects := t.Run("Effects", testFloatingNeighborEffects)
	library := t.Run("Library", testFloatingNeighborLibrary)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/floating-neighbors.kirsrc")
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
	previous := t.Run("PreviousInputs", testIntegerAlignmentInputs)
	if !inputs || !matrix || !effects || !library || !example || !previous {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := floatingNeighborCompilerInputs(t)
		// This graph is rejected by the checked KIR driver, not the raw C++
		// frontend. Memory checks compare the raw frontend's successful KIR
		// output; Inputs separately requires the driver's ownership rejection.
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": floatingNeighborReadOnlyOwnerSource})
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
		checkFrontendModuleMemoryCases(t, cases)
		t.Logf("%d floating neighbor compiler graphs", len(cases))
	})
}
