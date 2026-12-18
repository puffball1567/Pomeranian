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

func TestCPPFrontendIntegerConversion(t *testing.T) {
	buildFrontend(t)
	inputs := t.Run("Inputs", testIntegerConversionInputs)
	matrix := t.Run("Matrix", testIntegerConversionMatrix)
	effects := t.Run("Effects", testIntegerConversionEffects)
	library := t.Run("Library", testIntegerConversionLibrary)
	previous := t.Run("FloatingRegression", TestCPPFrontendFloatingIntegerDifferential)
	boundaries := t.Run("FloatingRejects", TestCPPFrontendFloatingIntegerRejectsInvalidBoundary)
	example := t.Run("Example", func(t *testing.T) {
		data, err := os.ReadFile("../../examples/integer-conversion.kirsrc")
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
		source := `function Evaluate(x:int64):int64{const a=tryInteger<int8>(x);const c=tryInteger<uint64>(x);return (a.ok?1:0)+int64(saturatingInteger<uint8>(x))+(c.ok?1:0);}function result():int64{return Evaluate(0);}`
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
			a := integerConversionExpected(uint64(x), 3, 0)
			b := integerConversionExpected(uint64(x), 3, 4)
			c := integerConversionExpected(uint64(x), 3, 7)
			sat, _ := strconv.ParseInt(b[2], 10, 64)
			if a[0] == "1" {
				sat++
			}
			if c[0] == "1" {
				sat++
			}
			return sat
		})
	})
	if !inputs || !matrix || !effects || !library || !previous || !boundaries || !example || !free {
		return
	}
	t.Run("CompilerMemory", func(t *testing.T) {
		cases := integerConversionCompilerInputs(t)
		checkFrontendModuleMemoryCases(t, cases)
		t.Logf("%d integer/floating conversion graphs", len(cases))
	})
}
