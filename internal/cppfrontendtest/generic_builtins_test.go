package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendGenericBuiltins(t *testing.T) {
	if !t.Run("Transport", testGenericBuiltinTransport) {
		return
	}
	ok := t.Run("Matrix", testGenericBuiltinMatrix)
	ok = t.Run("Effects", testGenericBuiltinEffects) && ok
	if ok {
		t.Run("CompilerMemory", testGenericBuiltinMemory)
	}
}

func testGenericBuiltinTransport(t *testing.T) {
	m := standardTextModule(t, genericBuiltinFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable generic builtin transport", err)
	}
	if _, err := kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	genericBuiltinEffectsModule(t)
	for i, c := range genericBuiltinCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			requireOrderedNumericRejection(t, i, out, diag, err)
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid generic builtin rejected", i, err, diag)
		}
	}
}

func testGenericBuiltinMatrix(t *testing.T) {
	m := standardTextModule(t, genericBuiltinFiles(), "main.kirsrc", sourcecompiler.Options{})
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
template<typename T> static void BuiltinWrite(T v){if constexpr(std::is_same_v<T,float>)std::cout<<(std::isnan(v)?UINT32_C(0x7fc00000):std::bit_cast<std::uint32_t>(v));else if constexpr(std::is_same_v<T,double>)std::cout<<(std::isnan(v)?UINT64_C(0x7ff8000000000000):std::bit_cast<std::uint64_t>(v));else std::cout<<static_cast<std::uint64_t>(v);std::cout<<' ';}
int main(){std::uint64_t a,b;std::uint32_t c,d;while(std::cin>>a>>b>>c>>d){`)
	for i, f := range numericConstraintFamilies() {
		fn := functions["Run"+f.name]
		args := "a,b"
		if f.name == "float32" {
			args = "c,d"
		}
		value, _, _ := kir.RecordFieldInfo(fn.Result, "values")
		fmt.Fprintf(&h, "{const auto v=%s(%s);std::cout<<v.F%d.size()<<' ';for(const auto item:v.F%d)BuiltinWrite(item);", fn.Symbol, args, value, value)
		if i >= 4 && i < 8 {
			counts, _, _ := kir.RecordFieldInfo(fn.Result, "counts")
			fmt.Fprintf(&h, "for(const auto item:v.F%d)std::cout<<item<<' ';", counts)
		} else if i >= 8 {
			flags, _, _ := kir.RecordFieldInfo(fn.Result, "flags")
			fmt.Fprintf(&h, "for(const auto flag:v.F%d)std::cout<<flag<<' ';", flags)
		}
		h.WriteString("}")
	}
	fmt.Fprintf(&h, "std::cout<<%s()<<'\\n';}}", functions["Legacy"].Symbol)
	for _, row := range genericBuiltinInputs() {
		fmt.Fprintln(&input, row.a, row.b, row.c, row.d)
		genericBuiltinExpected(&want, row)
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d input groups × ten types: 25 extrema per integer, 27 results and four predicates per float width, ten counts per unsigned width match handwritten Go; NaN outputs use classification, all other bits match", len(genericBuiltinInputs()))
}
