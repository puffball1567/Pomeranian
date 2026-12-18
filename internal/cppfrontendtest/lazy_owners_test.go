package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"testing"
)

func TestCPPFrontendLazyOwners(t *testing.T) {
	buildFrontend(t)
	inputs := t.Run("Inputs", testLazyOwnerInputs)
	effects := t.Run("Effects", testLazyOwnerEffects)
	bounded := t.Run("Bounded", testLazyBoundedOwners)
	library := t.Run("Library", testLazyOwnerLibrary)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/lazy-owners.kirsrc")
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
	previous := t.Run("FloatingNeighbors", testFloatingNeighborMatrix)
	if !inputs || !effects || !bounded || !library || !example || !previous {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := lazyOwnerCompilerCases(t)
		raw := make([]standardTextCompilerInput, 0, len(cases))
		for _, c := range cases {
			raw = append(raw, standardTextCompilerInput{c.path, c.frontendReject})
		}
		checkFrontendModuleMemoryCases(t, raw)
		t.Logf("%d raw frontend graphs; KIR rejections checked separately", len(raw))
	})
}
