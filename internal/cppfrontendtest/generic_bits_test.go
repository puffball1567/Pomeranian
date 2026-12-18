package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendGenericBits(t *testing.T) {
	if !t.Run("Transport", testGenericBitTransport) {
		return
	}
	ok := t.Run("Matrix", testGenericBitMatrix)
	ok = t.Run("Effects", testGenericBitEffects) && ok
	if ok {
		t.Run("CompilerMemory", testGenericBitMemory)
	}
}

func testGenericBitTransport(t *testing.T) {
	m := standardTextModule(t, genericBitsFiles(), "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("unstable generic bit transport", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil || bytes.Contains(cpp, []byte("__FAST_MATH__")) {
		t.Fatal("bit lowering or floating profile", err)
	}
	genericBitEffectsModule(t)
	for i, c := range genericBitCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			requireOrderedNumericRejection(t, i, out, diag, err)
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid generic bits rejected", i, err, diag)
		}
	}
}

func testGenericBitMatrix(t *testing.T) {
	m := standardTextModule(t, genericBitsFiles(), "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	var h, input, want strings.Builder
	h.WriteString("\n#include <iostream>\nint main(){std::uint64_t a,c;while(std::cin>>a>>c){")
	for _, width := range []int{8, 16, 32, 64} {
		fn := functions[fmt.Sprintf("Runuint%d", width)]
		values, _, _ := kir.RecordFieldInfo(fn.Result, "values")
		w, _, _ := kir.RecordFieldInfo(fn.Result, "width")
		single, _, _ := kir.RecordFieldInfo(fn.Result, "single")
		fmt.Fprintf(&h, "{const auto v=%s(a,c);for(const auto item:v.F%d)std::cout<<static_cast<std::uint64_t>(item)<<' ';std::cout<<v.F%d<<' '<<v.F%d<<' ';}", fn.Symbol, values, w, single)
	}
	fmt.Fprintf(&h, "std::cout<<%s()<<'\\n';}}", functions["Legacy"].Symbol)
	for _, row := range genericBitsInputs() {
		fmt.Fprintln(&input, row[0], row[1])
		for _, width := range []int{8, 16, 32, 64} {
			want.WriteString(handwrittenGenericBits(row[0], row[1], width))
		}
		want.WriteString("42\n")
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d input groups × four widths: 27 complete bit results, width and predicate each match handwritten Go; signed/unsigned rotation counts cover eight widths/types", len(genericBitsInputs()))
}
