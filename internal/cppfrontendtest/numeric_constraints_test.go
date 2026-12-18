package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendNumericConstraints(t *testing.T) {
	if !t.Run("Transport", testNumericConstraintTransport) {
		return
	}
	if t.Run("Matrix", testNumericConstraintMatrix) {
		t.Run("CompilerMemory", testNumericConstraintMemory)
	}
}

func testNumericConstraintTransport(t *testing.T) {
	m := standardTextModule(t, numericConstraintFiles(), "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(data, again) || bytes.Contains(data, []byte("parameter-number:")) || bytes.Contains(data, []byte("parameter-floating:")) {
		t.Fatal("unstable numeric-constraint transport", err)
	}
	if _, err = kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	for i, c := range numericConstraintCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			requireOrderedNumericRejection(t, i, out, diag, err)
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid numeric constraint input rejected", i, err, diag)
		}
	}
}

func testNumericConstraintMatrix(t *testing.T) {
	m := standardTextModule(t, numericConstraintFiles(), "main.kirsrc", sourcecompiler.Options{})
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
#include <type_traits>
template<typename T> static void NumericWrite(T v){if constexpr(std::is_same_v<T,float>)std::cout<<(std::isnan(v)?UINT32_C(0x7fc00000):std::bit_cast<std::uint32_t>(v));else if constexpr(std::is_same_v<T,double>)std::cout<<(std::isnan(v)?UINT64_C(0x7ff8000000000000):std::bit_cast<std::uint64_t>(v));else std::cout<<static_cast<std::uint64_t>(v);std::cout<<' ';}
int main(){std::uint64_t a,b;while(std::cin>>a>>b){`)
	for _, f := range numericConstraintFamilies() {
		fn := functions["Run"+f.name]
		value, _, _ := kir.RecordFieldInfo(fn.Result, "values")
		flags, _, _ := kir.RecordFieldInfo(fn.Result, "flags")
		fmt.Fprintf(&h, "{const auto v=%s(a,b);std::cout<<v.F%d.size()<<' ';for(const auto item:v.F%d)NumericWrite(item);for(const auto flag:v.F%d)std::cout<<flag<<' ';}", fn.Symbol, value, value, flags)
		if f.name == "float32" || f.name == "float64" {
			fmt.Fprintf(&h, "for(const auto v:%s(a,b))NumericWrite(v);", functions["Float"+f.name].Symbol)
		}
	}
	fmt.Fprintf(&h, "std::cout<<%s()<<'\\n';}}", functions["Legacy"].Symbol)
	for _, row := range numericConstraintInputs() {
		fmt.Fprintln(&input, row[0], row[1])
		numericConstraintExpected(&want, row)
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-ffp-contract=fast")
	t.Logf("%d pairs × ten types: fifteen full numeric values, three flags, and four extra outputs per float width match handwritten Go; only arithmetic NaN payload/sign are normalized", len(numericConstraintInputs()))
}
