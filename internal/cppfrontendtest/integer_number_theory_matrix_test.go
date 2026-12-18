package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func testIntegerNumberTheoryMatrix(t *testing.T) {
	m := standardTextModule(t, integerNumberTheoryFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable number theory transport", err)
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
	h.WriteString(`int main(){std::uint64_t x,y;unsigned narrow;while(std::cin>>x>>y>>narrow){`)
	for _, fixture := range collectionFixtures()[:8] {
		f := functions["Run"+fixture.name]
		if f.Symbol == "" {
			t.Fatal(fixture.name)
		}
		condition := "narrow == 0"
		if fixture.name == "int8" || fixture.name == "uint8" {
			condition = "true"
		}
		fmt.Fprintf(&h, `if(%s){const auto row=%s(x,y);`, condition, f.Symbol)
		for _, variant := range []string{"direct", "generic"} {
			v, typ, ok := kir.RecordFieldInfo(f.Result, variant)
			if !ok {
				t.Fatal(variant)
			}
			for _, field := range integerNumberTheoryFields {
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
	row := func(x, y uint64, narrow bool) {
		flag := 0
		if narrow {
			flag = 1
		}
		fmt.Fprintln(&input, x, y, flag)
		for i, fixture := range collectionFixtures()[:8] {
			if narrow && fixture.name != "int8" && fixture.name != "uint8" {
				continue
			}
			bits := []uint{8, 16, 32, 64}[i%4]
			tokens := integerNumberTheoryExpected(x, y, bits, i < 4)
			for repeat := 0; repeat < 2; repeat++ {
				want.WriteString(strings.Join(tokens, " "))
				want.WriteByte(' ')
			}
		}
		want.WriteByte('\n')
	}
	rows := integerNumberTheoryInputs()
	for _, r := range rows {
		row(r[0], r[1], false)
	}
	for a := uint64(0); a < 256; a++ {
		for b := uint64(0); b < 256; b++ {
			row(a, b, true)
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d pairs × eight widths/sign families plus all 65536 int8/uint8 operand patterns × five fields × direct/generic variants match handwritten Go big.Int", len(rows))
}
