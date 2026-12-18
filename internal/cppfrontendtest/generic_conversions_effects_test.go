package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"os"
	"strings"
	"testing"
)

const genericConversionEffectsSource = `import cpp {Mark} from "variadic_order";
function Touch<F extends floating>(a:F,digit:int64):F{Mark(digit);return a;}
function TouchInt<I extends integer>(a:I,digit:int64):I{Mark(digit);return a;}
function Checked<I extends integer,F extends floating>(a:F,fallback:I):I{const r=tryInteger<I>(Touch(a,1));return r.ok?r.value:fallback;}
function Cast<I extends integer,J extends integer>(a:J):I{return I(a);}
function Narrow<F extends floating>(a:F):float32{return float32(Touch(a,4));}
function Observe(flag:boolean,a:float64):{checked:int8,raw:int8,ok:boolean,integer:int16,narrow:float32,actual:int16}{if(flag){const checked=Checked(a,int8(77));const raw=tryInteger<int8>(Touch(a,2));const integer=int16(TouchInt(int64(-32769),3));const narrow=Narrow(a);const actual=Cast<int16,int64>(Mark(5));return {checked:checked,raw:raw.value,ok:raw.ok,integer:integer,narrow:narrow,actual:actual};}return {checked:int8(0),raw:int8(0),ok:false,integer:int16(0),narrow:float32(0.0),actual:int16(0)};}
function result():int64{return 42;}`

func genericConversionEffectsModule(t *testing.T) kir.Module {
	t.Helper()
	data, err := generateCPPImport(t, genericConversionEffectsSource, sourcecompiler.Options{Emit: "kir", CPPBindings: traceFixtureCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = kir.EmitCPP(m); err != nil {
		t.Fatal(err)
	}
	return m
}

func testGenericConversionEffects(t *testing.T) {
	m := genericConversionEffectsModule(t)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	header, err := os.ReadFile("testdata/variadic_order.hpp")
	if err != nil {
		t.Fatal(err)
	}
	cpp = []byte(strings.ReplaceAll(string(cpp), `#include "variadic_order.hpp"`, strings.TrimPrefix(string(header), "#pragma once\n")))
	var fn kir.Function
	for _, f := range m.Functions {
		if f.Name == "Observe" {
			fn = f
		}
	}
	var h, input, want strings.Builder
	h.WriteString("\n#include <iostream>\nint main(){int flag;std::uint64_t bits;while(std::cin>>flag>>bits){variadic_order::trace_value=0;variadic_order::call_count=0;")
	fmt.Fprintf(&h, "const auto v=%s(flag!=0,std::bit_cast<double>(bits));", fn.Symbol)
	for _, name := range []string{"checked", "raw", "ok", "integer", "narrow", "actual"} {
		field, _, _ := kir.RecordFieldInfo(fn.Result, name)
		if name == "narrow" {
			fmt.Fprintf(&h, "std::cout<<(std::isnan(v.F%d)?UINT32_C(0x7fc00000):std::bit_cast<std::uint32_t>(v.F%d))<<' ';", field, field)
		} else {
			fmt.Fprintf(&h, "std::cout<<static_cast<std::int64_t>(v.F%d)<<' ';", field)
		}
	}
	h.WriteString("std::cout<<variadic_order::trace()<<' '<<variadic_order::calls()<<'\\n';}}")
	for _, v := range []float64{-1.25, 127.75, 128, math.NaN(), math.Inf(1), math.Inf(-1), math.MaxFloat64, -math.SmallestNonzeroFloat64} {
		for _, flag := range []bool{false, true} {
			fmt.Fprintln(&input, boolDigit(flag), math.Float64bits(v))
			want.WriteString(handwrittenGenericConversionEffects(flag, v))
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-fsanitize=float-cast-overflow")
	t.Log("sixteen reached/unreached rows: conversion operands and generic cast actual trace 12345 once, including ordinary conversion failures; unreached branches make zero calls")
}

func handwrittenGenericConversionEffects(flag bool, a float64) string {
	if !flag {
		return "0 0 0 0 0 0 0 0\n"
	}
	var trace, calls int64
	mark := func(digit int64) { trace = trace*10 + digit; calls++ }
	touch := func(digit int64) float64 { mark(digit); return a }
	ok1, checked := handwrittenFloatingInteger(touch(1), 8, true)
	if !ok1 {
		checked = "77"
	}
	ok2, raw := handwrittenFloatingInteger(touch(2), 8, true)
	mark(3)
	original := int64(-32769)
	integer := int16(original)
	narrow := float32(touch(4))
	mark(5)
	actual := int16(5)
	return fmt.Sprintf("%s %s %d %d %d %d %d %d\n", checked, raw, boolDigit(ok2), integer, float32Bits(narrow), actual, trace, calls)
}
