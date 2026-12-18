package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendGenericSteps(t *testing.T) {
	if !t.Run("Transport", testGenericStepTransport) {
		return
	}
	ok := t.Run("Matrix", testGenericStepMatrix)
	ok = t.Run("Effects", testGenericStepEffects) && ok
	if ok {
		t.Run("CompilerMemory", testGenericStepMemory)
	}
}

func testGenericStepTransport(t *testing.T) {
	m := standardTextModule(t, genericStepFiles(), "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(data, again) || bytes.Contains(data, []byte("update-unit")) {
		t.Fatal("unstable step transport/private marker escaped", err)
	}
	if _, err := kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	genericStepEffectsModule(t)
	for i, c := range genericStepCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			requireOrderedNumericRejection(t, i, out, diag, err)
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid generic step rejected", i, err, diag)
		}
	}
}

func testGenericStepMatrix(t *testing.T) {
	m := standardTextModule(t, genericStepFiles(), "main.kirsrc", sourcecompiler.Options{})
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
template<typename T> static void StepWrite(T v){if constexpr(std::is_same_v<T,float>)std::cout<<(std::isnan(v)?UINT32_C(0x7fc00000):std::bit_cast<std::uint32_t>(v));else if constexpr(std::is_same_v<T,double>)std::cout<<(std::isnan(v)?UINT64_C(0x7ff8000000000000):std::bit_cast<std::uint64_t>(v));else std::cout<<static_cast<std::uint64_t>(v);std::cout<<' ';}
int main(){std::uint64_t a;std::uint32_t b;while(std::cin>>a>>b){`)
	for _, f := range numericConstraintFamilies() {
		arg := "a"
		if f.name == "float32" {
			arg = "static_cast<std::uint64_t>(b)"
		}
		fmt.Fprintf(&h, "for(const auto v:%s(%s))StepWrite(v);", functions["Run"+f.name].Symbol, arg)
	}
	fmt.Fprintf(&h, "std::cout<<%s()<<'\\n';}}", functions["Legacy"].Symbol)
	rows := genericConversionInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row.wide, row.narrow)
		want.WriteString(genericStepExpected(row))
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d groups × ten numeric types: thirty-nine values per integer and thirty-five per float match handwritten Go, including prefix/postfix statements, fixed/mixed writes, independent copies, callbacks and bounded for-update continue/break behavior", len(rows))
}
