package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func testIntegerConversionMatrix(t *testing.T) {
	m := standardTextModule(t, integerConversionFiles(), "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(m)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("unstable conversion transport", err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h, input, want strings.Builder
	h.WriteString("\n#include <vector>\n")
	h.WriteString(writer)
	h.WriteString(`int main(){std::uint64_t x;unsigned mode;while(std::cin>>x>>mode){`)
	for i, from := range collectionFixtures()[:8] {
		for j, to := range collectionFixtures()[:8] {
			condition := "mode == 0"
			if (i == 1 || i == 5) && (j == 0 || j == 4) {
				condition = "(mode == 0 || mode == 1)"
			}
			if i == 0 || i == 4 {
				condition = "(mode == 0 || mode == 2)"
			}
			f := functions["Run"+from.name+"To"+to.name]
			if f.Symbol == "" {
				t.Fatal(from.name, to.name)
			}
			fmt.Fprintf(&h, `if(%s){const auto row=%s(x);`, condition, f.Symbol)
			for _, field := range []string{"ok", "value", "sat", "gOK", "gValue", "gSat"} {
				slot, _, ok := kir.RecordFieldInfo(f.Result, field)
				if !ok {
					t.Fatal(field)
				}
				fmt.Fprintf(&h, `WriteValue(row.F%d);`, slot)
			}
			h.WriteString("}")
		}
	}
	h.WriteString("std::cout<<'\\n';}}")
	row := func(seed uint64, mode int) {
		fmt.Fprintln(&input, seed, mode)
		for i := 0; i < 8; i++ {
			for j := 0; j < 8; j++ {
				if mode == 1 && !((i == 1 || i == 5) && (j == 0 || j == 4)) {
					continue
				}
				if mode == 2 && i != 0 && i != 4 {
					continue
				}
				want.WriteString(strings.Join(integerConversionExpected(seed, i, j), " "))
				want.WriteByte(' ')
			}
		}
		want.WriteByte('\n')
	}
	seen := map[uint64]bool{}
	count := 0
	for _, pair := range integerSafeWideInputs() {
		for _, seed := range pair {
			if !seen[seed] {
				seen[seed] = true
				row(seed, 0)
				count++
			}
		}
	}
	for seed := uint64(0); seed < 65536; seed++ {
		row(seed, 1)
	}
	for seed := uint64(0); seed < 256; seed++ {
		row(seed, 2)
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d unique wide seeds × 64 type pairs; all 65536 int16/uint16 patterns to int8/uint8; all 256 int8/uint8 patterns to eight targets; six fields cover direct/generic checked/saturating results", count)
}
