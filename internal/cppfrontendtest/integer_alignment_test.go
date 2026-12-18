package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

func TestCPPFrontendIntegerAlignment(t *testing.T) {
	buildFrontend(t)
	inputs := t.Run("Inputs", testIntegerAlignmentInputs)
	matrix := t.Run("Matrix", testIntegerAlignmentMatrix)
	effects := t.Run("Effects", testIntegerAlignmentEffects)
	library := t.Run("Library", testIntegerAlignmentLibrary)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/integer-alignment.kirsrc")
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
		source := `function Evaluate(x:int64):int64{const n=uint64(x);const a=x%3==0?uint64(0):x%3==1?uint64(3):uint64(16);const c=tryBitCeil(n);const up=tryAlignUp(n,a);const down=tryAlignDown(n,a);return (c.ok?1:0)+(up.ok?1:0)+(down.ok?1:0)+(isAligned(n,a)?1:0);}function result():int64{return Evaluate(0);}`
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
			a := uint64(16)
			if x%3 == 0 {
				a = 0
			} else if x%3 == 1 {
				a = 3
			}
			values := integerAlignmentExpected(uint64(x), a, 64)
			var count int64
			for _, i := range []int{0, 2, 4, 6} {
				if values[i] == "1" {
					count++
				}
			}
			return count
		})
	})
	previous := t.Run("PreviousInputs", testIntegerNumberTheoryInputs)
	if !inputs || !matrix || !effects || !library || !example || !free || !previous {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := integerAlignmentCompilerInputs(t)
		checkFrontendModuleMemoryCases(t, cases)
		t.Logf("%d checked ceiling/alignment graphs", len(cases))
	})
}
