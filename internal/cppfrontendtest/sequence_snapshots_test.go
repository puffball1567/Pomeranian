package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

func TestCPPFrontendSequenceSnapshots(t *testing.T) {
	buildFrontend(t)
	inputs := t.Run("Inputs", testSequenceSnapshotInputs)
	arrays := t.Run("Arrays", testSequenceSnapshotArrays)
	bytes := t.Run("Bytes", testSequenceSnapshotBytes)
	effects := t.Run("Effects", testSequenceSnapshotEffects)
	library := t.Run("Library", testSequenceSnapshotLibrary)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/sequence-snapshots.kirsrc")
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
		source := `function Evaluate(x:int64):int64{const xs:[3]int64=[40,1,2];let result=0;for(const [index,value] of xs.entries()){if(index==x){result+=value;}}return result;}function result():int64{return Evaluate(0);}`
		data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true, FreestandingMaxArrayElements: 3}, strings.NewReader(source))
		if err != nil {
			t.Fatal(err)
		}
		m, err := kir.Decode(data)
		if err != nil || m.Memory != "" {
			t.Fatal("indexed loop unexpectedly requires hosted storage", err)
		}
		cpp, err := kir.EmitCPP(m)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(cpp), "kir_sequence_snapshot") {
			t.Fatal("indexed loop snapshot allocation was not elided")
		}
		symbol := ""
		for _, f := range m.Functions {
			if f.Name == "Evaluate" {
				symbol = f.Symbol
			}
		}
		if symbol == "" {
			t.Fatal("missing function")
		}
		checkFreestandingDifferential(t, cpp, symbol, func(x int64) int64 {
			for i, v := range []int64{40, 1, 2} {
				if int64(i) == x {
					return v
				}
			}
			return 0
		})
	})
	previous := t.Run("PreviousInputs", func(t *testing.T) {
		t.Run("CheckedAccess", testSequenceInputs)
		t.Run("IndexedShape", testValueMethodIterationInputs)
	})
	if !inputs || !arrays || !bytes || !effects || !library || !example || !free || !previous {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		inputs := sequenceSnapshotCompilerInputs(t)
		checkFrontendModuleMemoryCases(t, inputs)
		t.Logf("%d sequence-snapshot graphs", len(inputs))
	})
}
