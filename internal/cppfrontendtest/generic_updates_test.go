package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendGenericUpdates(t *testing.T) {
	if !t.Run("Transport", testGenericUpdateTransport) {
		return
	}
	ok := t.Run("Matrix", testGenericUpdateMatrix)
	ok = t.Run("Effects", testGenericUpdateEffects) && ok
	if ok {
		t.Run("CompilerMemory", testGenericUpdateMemory)
	}
}

func testGenericUpdateTransport(t *testing.T) {
	m := standardTextModule(t, genericUpdateFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable generic-update KIR", err)
	}
	if _, err = kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	genericUpdateEffectsModule(t)
	for i, c := range genericUpdateCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			requireOrderedNumericRejection(t, i, out, diag, err)
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid generic update rejected", i, err, diag)
		}
	}
}

func testGenericUpdateMatrix(t *testing.T) {
	m := standardTextModule(t, genericUpdateFiles(), "main.kirsrc", sourcecompiler.Options{})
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
template<typename T> static void UpdateWrite(T v){if constexpr(std::is_same_v<T,float>)std::cout<<(std::isnan(v)?UINT32_C(0x7fc00000):std::bit_cast<std::uint32_t>(v));else if constexpr(std::is_same_v<T,double>)std::cout<<(std::isnan(v)?UINT64_C(0x7ff8000000000000):std::bit_cast<std::uint64_t>(v));else std::cout<<static_cast<std::uint64_t>(v);std::cout<<' ';}
int main(){std::uint64_t a,b;std::int64_t count;while(std::cin>>a>>b>>count){`)
	for i, f := range numericConstraintFamilies() {
		fn := functions["Run"+f.name]
		value, _, _ := kir.RecordFieldInfo(fn.Result, "values")
		fmt.Fprintf(&h, "{const auto v=%s(a,b,count);std::cout<<v.F%d.size()<<' ';for(const auto item:v.F%d)UpdateWrite(item);", fn.Symbol, value, value)
		if i < 8 {
			flags, _, _ := kir.RecordFieldInfo(fn.Result, "flags")
			fmt.Fprintf(&h, "for(const auto flag:v.F%d)std::cout<<flag<<' ';", flags)
		}
		h.WriteString("}")
	}
	h.WriteString("std::cout<<'\\n';}}")
	for i, row := range genericUpdateInputs() {
		count := int64(i % 7)
		fmt.Fprintln(&input, row[0], row[1], count)
		genericUpdateExpected(&want, row, count)
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-ffp-contract=fast")
	t.Logf("%d pairs × ten types: 41 numeric values and six flags per integer type, 26 numeric values per float width match handwritten Go; arbitrary precision checks overflow and saturation", len(genericUpdateInputs()))
}
