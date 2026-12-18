package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

func TestCPPFrontendIntegerSafe(t *testing.T) {
	buildFrontend(t)
	inputs := t.Run("Inputs", testIntegerSafeInputs)
	matrix := t.Run("Matrix", testIntegerSafeMatrix)
	effects := t.Run("Effects", testIntegerSafeEffects)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/integer-safe.kirsrc")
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
		source := `function Evaluate(x:int64):int64{const q=tryDiv(x,0);const r=tryRem(x,-1);const n=tryNeg(x);const a=tryAbs(x);return saturatingAbs(r.value)+(q.ok?1:0)+(n.ok?1:0)+(a.ok?1:0)+(saturatingNeg(x)>=0?1:0);}function result():int64{return Evaluate(0);}`
		data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true, FreestandingMaxRecordFields: 2}, strings.NewReader(source))
		if err != nil {
			t.Fatal(err)
		}
		m, err := kir.Decode(data)
		if err != nil || m.Memory != "" {
			t.Fatal("unexpected hosted dependency", err)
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
			values := integerSafeExpected(uint64(x), ^uint64(0), 64, true)
			var result int64
			if values[4] == "1" {
				result++
			}
			if values[6] == "1" {
				result++
			}
			// The successful remainder by -1 is zero for every input.
			if x <= 0 {
				result++
			}
			return result
		})
	})
	if !inputs || !matrix || !effects || !example || !free {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := integerSafeCompilerInputs(t)
		checkFrontendModuleMemoryCases(t, cases)
		t.Logf("%d safe integer graphs", len(cases))
	})
}
