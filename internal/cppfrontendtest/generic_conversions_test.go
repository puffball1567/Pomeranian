package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendGenericConversions(t *testing.T) {
	if !t.Run("Transport", testGenericConversionTransport) {
		return
	}
	ok := t.Run("Matrix", testGenericConversionMatrix)
	ok = t.Run("Effects", testGenericConversionEffects) && ok
	if ok {
		t.Run("CompilerMemory", testGenericConversionMemory)
	}
}

func testGenericConversionTransport(t *testing.T) {
	m := standardTextModule(t, genericConversionFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable generic conversion transport", err)
	}
	if _, err := kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	genericConversionEffectsModule(t)
	for i, c := range genericConversionCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			requireOrderedNumericRejection(t, i, out, diag, err)
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid generic conversion rejected", i, err, diag)
		}
	}
}

func testGenericConversionMatrix(t *testing.T) {
	m := standardTextModule(t, genericConversionFiles(), "main.kirsrc", sourcecompiler.Options{})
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
template<typename T> static void ConversionWrite(T v){if constexpr(std::is_same_v<T,float>)std::cout<<(std::isnan(v)?UINT32_C(0x7fc00000):std::bit_cast<std::uint32_t>(v));else if constexpr(std::is_same_v<T,double>)std::cout<<(std::isnan(v)?UINT64_C(0x7ff8000000000000):std::bit_cast<std::uint64_t>(v));else std::cout<<static_cast<std::uint64_t>(v);std::cout<<' ';}
int main(){std::uint64_t a;std::uint32_t b;while(std::cin>>a>>b){`)
	for _, from := range []string{"float32", "float64"} {
		for _, to := range numericConstraintFamilies()[:8] {
			fn := functions["RunChecked"+to.name+"_"+from]
			values, _, _ := kir.RecordFieldInfo(fn.Result, "values")
			ok, _, _ := kir.RecordFieldInfo(fn.Result, "ok")
			argument := "std::bit_cast<double>(a)"
			if from == "float32" {
				argument = "std::bit_cast<float>(b)"
			}
			fmt.Fprintf(&h, "{const auto v=%s(%s);for(const auto item:v.F%d)ConversionWrite(item);ConversionWrite(v.F%d);}", fn.Symbol, argument, values, ok)
		}
	}
	for i, from := range numericConstraintFamilies() {
		fn := functions["RunNumeric"+from.name]
		argument := "a"
		if from.name == "float32" {
			argument = "static_cast<std::uint64_t>(b)"
		}
		fmt.Fprintf(&h, "{const auto v=%s(%s);", fn.Symbol, argument)
		prefix, typ := "v", fn.Result
		if i < 8 {
			integers, record, _ := kir.RecordFieldInfo(fn.Result, "integers")
			for _, to := range numericConstraintFamilies()[:8] {
				field, _, _ := kir.RecordFieldInfo(record, to.name)
				fmt.Fprintf(&h, "ConversionWrite(v.F%d.F%d);", integers, field)
			}
			floats, record, _ := kir.RecordFieldInfo(fn.Result, "floats")
			prefix, typ = fmt.Sprintf("v.F%d", floats), record
		}
		for _, name := range []string{"narrow", "wide"} {
			field, _, _ := kir.RecordFieldInfo(typ, name)
			fmt.Fprintf(&h, "ConversionWrite(%s.F%d);", prefix, field)
		}
		h.WriteString("}")
	}
	fmt.Fprintf(&h, "std::cout<<%s()<<'\\n';}}", functions["Legacy"].Symbol)
	rows := genericConversionInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row.wide, row.narrow)
		want.WriteString(handwrittenGenericConversions(row))
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-fsanitize=float-cast-overflow")
	t.Logf("%d input groups: sixteen checked float/integer pairs × seven values/one flag, sixty-four integer conversion pairs, twenty numeric-to-float pairs and a default callback match handwritten Go; NaNs compare by classification", len(rows))
}
