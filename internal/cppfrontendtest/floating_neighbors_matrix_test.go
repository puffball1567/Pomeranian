package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"strings"
	"testing"
)

func testFloatingNeighborMatrix(t *testing.T) {
	m := standardTextModule(t, floatingNeighborFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable transport", err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	var h, input, want strings.Builder
	h.WriteString(`
#include <iostream>
static void Write64(double v){std::cout<<(std::isnan(v)?std::uint64_t{0x7ff8000000000000}:std::bit_cast<std::uint64_t>(v))<<' ';}
static void Write32(float v){std::cout<<(std::isnan(v)?std::uint32_t{0x7fc00000}:std::bit_cast<std::uint32_t>(v))<<' ';}
int main(){std::uint64_t a,b;std::uint32_t c,d;while(std::cin>>a>>b>>c>>d){`)
	for _, name := range []string{"Wide", "Narrow"} {
		f := functions[name]
		if f.Symbol == "" {
			t.Fatal(name)
		}
		x, y, typ, write := "a", "b", "double", "Write64"
		if name == "Narrow" {
			x, y, typ, write = "c", "d", "float", "Write32"
		}
		fmt.Fprintf(&h, `{const auto row=%s(std::bit_cast<%s>(%s),std::bit_cast<%s>(%s));`, f.Symbol, typ, x, typ, y)
		for _, variant := range []string{"direct", "generic"} {
			slot, _, ok := kir.RecordFieldInfo(f.Result, variant)
			if !ok {
				t.Fatal(variant)
			}
			fmt.Fprintf(&h, `for(auto v:row.F%d)%s(v);`, slot, write)
		}
		h.WriteString("}")
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := floatingNeighborInputs()
	for _, r := range rows {
		fmt.Fprintln(&input, r.a, r.b, r.c, r.d)
		wide := handwrittenFloatingNeighbors64(math.Float64frombits(r.a), math.Float64frombits(r.b))
		narrow := handwrittenFloatingNeighbors32(math.Float32frombits(r.c), math.Float32frombits(r.d))
		for i := 0; i < 2; i++ {
			for _, v := range wide {
				fmt.Fprint(&want, floatingMathBits64(v), " ")
			}
		}
		for i := 0; i < 2; i++ {
			for _, v := range narrow {
				fmt.Fprint(&want, floatingMathBits32(v), " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d rows × two widths × four operations × direct/generic variants: exact non-NaN bits and NaN classification; every exponent transition and seeded bits", len(rows))
}
