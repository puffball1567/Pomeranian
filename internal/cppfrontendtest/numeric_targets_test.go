package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendNumericTargets(t *testing.T) {
	if !t.Run("Transport", testNumericTargetTransport) {
		return
	}
	ok := t.Run("Matrix", testNumericTargetMatrix)
	ok = t.Run("Effects", testNumericTargetEffects) && ok
	if ok {
		t.Run("CompilerMemory", testNumericTargetMemory)
	}
}

func testNumericTargetTransport(t *testing.T) {
	m := standardTextModule(t, numericTargetFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable numeric target transport", err)
	}
	if _, err := kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	numericTargetEffectsModule(t)
	for i, c := range numericTargetCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			requireOrderedNumericRejection(t, i, out, diag, err)
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid numeric target rejected", i, err, diag)
		}
	}
}

func testNumericTargetMatrix(t *testing.T) {
	m := standardTextModule(t, numericTargetFiles(), "main.kirsrc", sourcecompiler.Options{})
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
template<typename T> static void TargetWrite(T v){if constexpr(std::is_same_v<T,float>)std::cout<<(std::isnan(v)?UINT32_C(0x7fc00000):std::bit_cast<std::uint32_t>(v));else if constexpr(std::is_same_v<T,double>)std::cout<<(std::isnan(v)?UINT64_C(0x7ff8000000000000):std::bit_cast<std::uint64_t>(v));else std::cout<<static_cast<std::uint64_t>(v);std::cout<<' ';}
int main(){std::uint64_t a;std::uint32_t b;while(std::cin>>a>>b){`)
	argument := func(index int, f collectionFixture) string {
		switch f.name {
		case "float32":
			return "std::bit_cast<float>(b)"
		case "float64":
			return "std::bit_cast<double>(a)"
		}
		if index < 4 {
			return fmt.Sprintf("std::bit_cast<%s>(static_cast<std::make_unsigned_t<%s>>(a))", f.cpp, f.cpp)
		}
		return fmt.Sprintf("static_cast<%s>(a)", f.cpp)
	}
	families := numericConstraintFamilies()
	for _, to := range families[8:] {
		for i, from := range families {
			fn := functions["Floating"+to.name+"From"+from.name]
			fmt.Fprintf(&h, "TargetWrite(%s(%s));", fn.Symbol, argument(i, from))
		}
	}
	for _, to := range families {
		for i, from := range families[:8] {
			fn := functions["Number"+to.name+"From"+from.name]
			fmt.Fprintf(&h, "TargetWrite(%s(%s));", fn.Symbol, argument(i, from))
		}
	}
	for i, f := range families {
		fmt.Fprintf(&h, "for(const auto v:%s(%s))TargetWrite(v);", functions["Observe"+f.name].Symbol, argument(i, f))
	}
	for i, f := range families[8:] {
		fmt.Fprintf(&h, "for(const auto v:%s(%s))TargetWrite(v);", functions["Defaults"+f.name].Symbol, argument(i+8, f))
	}
	fmt.Fprintf(&h, "std::cout<<%s()<<'\\n';}}", functions["Legacy"].Symbol)
	rows := genericConversionInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row.wide, row.narrow)
		want.WriteString(numericTargetExpected(row))
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-fsanitize=float-cast-overflow")
	t.Logf("%d groups: twenty floating-target and eighty number-target conversion pairs, ten identity/unit pairs and six floating default/unit/callback values match handwritten Go; every non-NaN bit matches", len(rows))
}
