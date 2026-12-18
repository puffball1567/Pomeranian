package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"testing"
)

func TestCPPFrontendOwnerSelection(t *testing.T) {
	buildFrontend(t)
	inputs := t.Run("Inputs", testOwnerSelectionInputs)
	effects := t.Run("Effects", testOwnerSelectionEffects)
	bounded := t.Run("Bounded", testOwnerSelectionBounded)
	library := t.Run("Library", testOwnerSelectionLibrary)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/owner-selection.kirsrc")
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
	previous := t.Run("LazyOwners", testLazyOwnerEffects)
	recordValues := t.Run("OwnedRecords", TestCPPFrontendOwnedRecordsDifferential)
	values := t.Run("OwnedValuesRejections", TestCPPFrontendOwnedValuesRejections)
	records := t.Run("OwnedRecordsRejections", TestCPPFrontendOwnedRecordsRejections)
	if !inputs || !effects || !bounded || !library || !example || !previous || !recordValues || !values || !records {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := ownerSelectionCompilerCases(t)
		raw := make([]standardTextCompilerInput, 0, len(cases))
		for _, c := range cases {
			raw = append(raw, standardTextCompilerInput{c.path, c.frontendReject})
		}
		checkFrontendModuleMemoryCases(t, raw)
		t.Logf("%d raw frontend graphs; KIR rejections checked separately", len(raw))
	})
}
