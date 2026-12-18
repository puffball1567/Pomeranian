package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestCPPFrontendIntegerNumberTheory(t *testing.T) {
	buildFrontend(t)
	inputs := t.Run("Inputs", testIntegerNumberTheoryInputs)
	matrix := t.Run("Matrix", testIntegerNumberTheoryMatrix)
	effects := t.Run("Effects", testIntegerNumberTheoryEffects)
	library := t.Run("Library", testIntegerNumberTheoryLibrary)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/integer-number-theory.kirsrc")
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
		source := `function Evaluate(x:int64):int64{const g=tryGcd(x,12);const l=tryLcm(x,0);return midpoint(x,0)+g.value+(l.ok?1:0);}function result():int64{return Evaluate(0);}`
		data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true, FreestandingMaxRecordFields: 2}, strings.NewReader(source))
		if err != nil {
			t.Fatal(err)
		}
		m, err := kir.Decode(data)
		if err != nil || m.Memory != "" {
			t.Fatal("hosted dependency", err)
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
			t.Fatal("missing function")
		}
		checkFreestandingDifferential(t, cpp, symbol, func(x int64) int64 {
			middle, _ := strconv.ParseUint(integerNumberTheoryExpected(uint64(x), 0, 64, true)[0], 10, 64)
			g, _ := strconv.ParseUint(integerNumberTheoryExpected(uint64(x), 12, 64, true)[2], 10, 64)
			return int64(middle) + int64(g) + 1
		})
	})
	previous := t.Run("PreviousInputs", testIntegerSafeInputs)
	if !inputs || !matrix || !effects || !library || !example || !free || !previous {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := integerNumberTheoryCompilerInputs(t)
		checkFrontendModuleMemoryCases(t, cases)
		t.Logf("%d midpoint/GCD/LCM graphs", len(cases))
	})
}
