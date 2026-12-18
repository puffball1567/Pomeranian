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

const numericTargetEffectsSource = `import cpp {Mark} from "variadic_order";
function Touch<S extends number>(a:S,digit:int64):S{Mark(digit);return a;}
function Construct<F extends floating,S extends number>(a:S,shape:F):F{return F(Touch(a,1));}
function Flexible<N extends number,I extends integer>(a:I,shape:N):N{return N(Touch(a,2));}
function Self<N extends number>(a:N):N{return N(Touch(a,3));}
function Unused<F extends floating,S extends number>(a:S):void{F(Touch(a,4));}
function Offset<F extends floating>(a:F,b:F=F(1)):F{return a+b;}
function Observe(flag:boolean,a:float64,n:int64):{converted:float32,flexible:float64,identity:float64,offset:float64}{if(flag){const converted=Construct(a,float32(0.0));const flexible=Flexible(n,0.0);const identity=Self(a);Unused<float32,float64>(a);const offset=Offset(Touch(a,5));return {converted:converted,flexible:flexible,identity:identity,offset:offset};}return {converted:float32(0.0),flexible:0.0,identity:0.0,offset:0.0};}
function result():int64{return 42;}`

func numericTargetEffectsModule(t *testing.T) kir.Module {
	t.Helper()
	data, err := generateCPPImport(t, numericTargetEffectsSource, sourcecompiler.Options{Emit: "kir", CPPBindings: traceFixtureCatalog(t)})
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

func testNumericTargetEffects(t *testing.T) {
	m := numericTargetEffectsModule(t)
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
	h.WriteString(`
#include <iostream>
int main(){int flag;std::uint64_t bits,integer;while(std::cin>>flag>>bits>>integer){variadic_order::trace_value=0;variadic_order::call_count=0;`)
	fmt.Fprintf(&h, "const auto v=%s(flag!=0,std::bit_cast<double>(bits),std::bit_cast<std::int64_t>(integer));", fn.Symbol)
	for _, name := range []string{"converted", "flexible", "identity", "offset"} {
		field, _, _ := kir.RecordFieldInfo(fn.Result, name)
		integer, nan := "std::uint64_t", "UINT64_C(0x7ff8000000000000)"
		if name == "converted" {
			integer, nan = "std::uint32_t", "UINT32_C(0x7fc00000)"
		}
		fmt.Fprintf(&h, "std::cout<<(std::isnan(v.F%d)?%s:std::bit_cast<%s>(v.F%d))<<' ';", field, nan, integer, field)
	}
	h.WriteString("std::cout<<variadic_order::trace()<<' '<<variadic_order::calls()<<'\\n';}}")
	rows := []struct {
		a float64
		n int64
	}{{-1.25, -1}, {math.Copysign(0, -1), -9223372036854775808}, {math.MaxFloat64, 9223372036854775807}, {math.NaN(), 42}, {math.Inf(1), -42}, {math.Inf(-1), 0}, {math.SmallestNonzeroFloat64, 1}, {0x1.ffffffp127, 16777217}}
	for _, row := range rows {
		for _, flag := range []bool{false, true} {
			fmt.Fprintln(&input, boolDigit(flag), math.Float64bits(row.a), uint64(row.n))
			if !flag {
				want.WriteString("0 0 0 0 0 0\n")
				continue
			}
			var trace, calls int64
			mark := func(d int64) { trace = trace*10 + d; calls++ }
			mark(1)
			converted := float32(row.a)
			mark(2)
			flexible := float64(row.n)
			mark(3)
			identity := row.a
			mark(4)
			_ = float32(row.a)
			mark(5)
			offset := row.a + 1
			fmt.Fprintln(&want, float32Bits(converted), float64Bits(flexible), float64Bits(identity), float64Bits(offset), trace, calls)
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-fsanitize=float-cast-overflow")
	t.Log("sixteen reached/unreached rows: symbolic float/number casts, identity, discarded cast and typed-default calls trace 12345 exactly once; unreached branches make zero calls")
}
