package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

func TestCPPFrontendSequenceAccess(t *testing.T) {
	buildFrontend(t)
	inputs := t.Run("Inputs", testSequenceInputs)
	arrays := t.Run("Arrays", testSequenceArrays)
	bytes := t.Run("Bytes", testSequenceBytes)
	maps := t.Run("MapSizes", testSequenceMapSizes)
	effects := t.Run("Effects", testSequenceEffects)
	library := t.Run("Library", testSequenceLibrary)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/sequence-access.kirsrc")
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
	free := t.Run("Freestanding", func(t *testing.T) {
		source := `function Evaluate(i:int64):int64{const xs:[2]int64=[40,2];const item=xs.at(i);return item.ok?item.value+xs.length:xs.length;}function result():int64{return Evaluate(0);}`
		data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true, FreestandingMaxArrayElements: 2, FreestandingMaxRecordFields: 3}, strings.NewReader(source))
		if err != nil {
			t.Fatal(err)
		}
		m, err := kir.Decode(data)
		if err != nil || m.Memory != "" {
			t.Fatal("unexpected freestanding memory policy", err)
		}
		cpp, err := kir.EmitCPP(m)
		if err != nil {
			t.Fatal(err)
		}
		symbol := ""
		for _, f := range m.Functions {
			if f.Name == "Evaluate" {
				symbol = f.Symbol
			}
		}
		if symbol == "" {
			t.Fatal("missing freestanding function")
		}
		checkFreestandingDifferential(t, cpp, symbol, func(i int64) int64 {
			pos := sequenceReferencePosition("int64", uint64(i), 2, true)
			if pos < 0 {
				return 2
			}
			return []int64{40, 2}[pos] + 2
		})
	})
	previous := t.Run("PreviousInputs", testTextValueInputs)
	if !inputs || !arrays || !bytes || !maps || !effects || !library || !example || !free || !previous {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		inputs := sequenceCompilerInputs(t)
		checkFrontendModuleMemoryCases(t, inputs)
		t.Logf("%d sequence/property graphs", len(inputs))
	})
}
