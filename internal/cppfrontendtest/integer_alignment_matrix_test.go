package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func testIntegerAlignmentMatrix(t *testing.T) {
	m := standardTextModule(t, integerAlignmentFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable alignment transport", err)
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
	h.WriteString(`int main(){std::uint64_t x,y;unsigned mode;while(std::cin>>x>>y>>mode){`)
	for i, family := range collectionFixtures()[4:8] {
		f := functions["Run"+family.name]
		if f.Symbol == "" {
			t.Fatal(family.name)
		}
		condition := "mode == 0"
		if i == 0 {
			condition = "(mode == 0 || mode == 1)"
		}
		if i == 1 {
			condition = "(mode == 0 || mode == 2)"
		}
		fmt.Fprintf(&h, `if(%s){const auto row=%s(x,y);`, condition, f.Symbol)
		for _, variant := range []string{"direct", "generic"} {
			v, typ, ok := kir.RecordFieldInfo(f.Result, variant)
			if !ok {
				t.Fatal(variant)
			}
			for _, field := range integerAlignmentFields {
				slot, _, ok := kir.RecordFieldInfo(typ, field)
				if !ok {
					t.Fatal(field)
				}
				fmt.Fprintf(&h, `WriteValue(row.F%d.F%d);`, v, slot)
			}
		}
		h.WriteString("}")
	}
	h.WriteString("std::cout<<'\\n';}}")
	row := func(x, y uint64, mode int) {
		fmt.Fprintln(&input, x, y, mode)
		for i, bits := range []uint{8, 16, 32, 64} {
			if mode == 1 && i != 0 {
				continue
			}
			if mode == 2 && i != 1 {
				continue
			}
			tokens := integerAlignmentExpected(x, y, bits)
			for repeat := 0; repeat < 2; repeat++ {
				want.WriteString(strings.Join(tokens, " "))
				want.WriteByte(' ')
			}
		}
		want.WriteByte('\n')
	}
	rows := integerAlignmentInputs()
	for _, r := range rows {
		row(r[0], r[1], 0)
	}
	for n := uint64(0); n < 256; n++ {
		for a := uint64(0); a < 256; a++ {
			row(n, a, 1)
		}
	}
	for n := uint64(0); n < 65536; n++ {
		row(n, uint64(1)<<(n%16), 2)
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d boundary/seeded pairs × four unsigned widths; all 65536 uint8 pairs; all 65536 uint16 values with cycling power-of-two alignments; seven fields × direct/generic variants match handwritten Go big.Int", len(rows))
}
