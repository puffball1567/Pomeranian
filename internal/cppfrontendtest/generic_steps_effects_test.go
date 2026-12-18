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

const genericStepEffectsSource = `import cpp {Mark} from "variadic_order";
function Index(digit:int64):int64{Mark(digit);return 0;}
function Indexed<T extends number>(a:T):[2]T{let xs=[a,a];++xs[Index(1)];xs[Index(2)]--;return xs;}
function Mixed<T extends number>(a:T):[3]T{let state={values:[[a,a],[a,a]],value:a};++state.values[Index(1)][Index(2)];state.values[Index(3)][Index(4)]--;return [state.values[0][0],state.values[0][1],state.value];}
function Loop<T extends number>(a:T):[2]T{let xs=[a,a];let count=0;for(;count<3;xs[Index(1)]++){count++;if(count==1){continue;}}for(let i=0;i<3;--xs[Index(2)]){i++;if(i==2){break;}}return xs;}
function ObserveArray(flag:boolean,a:float64):[2]float64{return flag?Indexed(a):[0.0,0.0];}
function ObserveMixed(flag:boolean,a:float32):[3]float32{return flag?Mixed(a):[float32(0.0),float32(0.0),float32(0.0)];}
function ObserveLoop(flag:boolean,a:int8):[2]int8{return flag?Loop(a):[int8(0),int8(0)];}
function result():int64{return 42;}`

func genericStepEffectsModule(t *testing.T) kir.Module {
	t.Helper()
	data, err := generateCPPImport(t, genericStepEffectsSource, sourcecompiler.Options{Emit: "kir", CPPBindings: traceFixtureCatalog(t)})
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

func testGenericStepEffects(t *testing.T) {
	m := genericStepEffectsModule(t)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	header, err := os.ReadFile("testdata/variadic_order.hpp")
	if err != nil {
		t.Fatal(err)
	}
	cpp = []byte(strings.ReplaceAll(string(cpp), `#include "variadic_order.hpp"`, strings.TrimPrefix(string(header), "#pragma once\n")))
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	var h, input, want strings.Builder
	h.WriteString(`
#include <iostream>
template<typename T> static void StepEffectWrite(T v){if constexpr(std::is_same_v<T,float>)std::cout<<(std::isnan(v)?UINT32_C(0x7fc00000):std::bit_cast<std::uint32_t>(v));else if constexpr(std::is_same_v<T,double>)std::cout<<(std::isnan(v)?UINT64_C(0x7ff8000000000000):std::bit_cast<std::uint64_t>(v));else std::cout<<static_cast<std::uint64_t>(v);std::cout<<' ';}
int main(){int flag;std::uint64_t a;std::uint32_t b;while(std::cin>>flag>>a>>b){`)
	for i, name := range []string{"ObserveArray", "ObserveMixed", "ObserveLoop"} {
		argument := "std::bit_cast<double>(a)"
		if i == 1 {
			argument = "std::bit_cast<float>(b)"
		}
		if i == 2 {
			argument = "std::bit_cast<std::int8_t>(static_cast<std::uint8_t>(a))"
		}
		fmt.Fprintf(&h, "{variadic_order::trace_value=0;variadic_order::call_count=0;const auto values=%s(flag!=0,%s);for(const auto v:values)StepEffectWrite(v);std::cout<<variadic_order::trace()<<' '<<variadic_order::calls()<<' ';}", functions[name].Symbol, argument)
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := []floatingClassificationInput{{math.Float64bits(-0.0), 0x80000000}, {0x8000000000000000, 1}, {math.Float64bits(1.25), math.Float32bits(-1.25)}, {math.Float64bits(math.Inf(1)), math.Float32bits(float32(math.Inf(-1)))}, {math.Float64bits(math.NaN()), 0x7f800001}, {^uint64(0), 0x7f7fffff}, {127, 0x4b800000}, {128, 0xcb800000}}
	for _, row := range rows {
		for _, flag := range []bool{false, true} {
			fmt.Fprintln(&input, boolDigit(flag), row.wide, row.narrow)
			var trace, calls int64
			mark := func(d int64) int { trace = trace*10 + d; calls++; return 0 }
			a := math.Float64frombits(row.wide)
			first := [2]float64{}
			if flag {
				first = [2]float64{a, a}
				first[mark(1)]++
				first[mark(2)]--
			}
			for _, v := range first {
				fmt.Fprint(&want, float64Bits(v), " ")
			}
			fmt.Fprint(&want, trace, " ", calls, " ")
			trace, calls = 0, 0
			b := math.Float32frombits(row.narrow)
			mixed := [3]float32{}
			if flag {
				state := struct {
					values [2][2]float32
					value  float32
				}{[2][2]float32{{b, b}, {b, b}}, b}
				state.values[mark(1)][mark(2)]++
				state.values[mark(3)][mark(4)]--
				mixed = [3]float32{state.values[0][0], state.values[0][1], state.value}
			}
			for _, v := range mixed {
				fmt.Fprint(&want, float32Bits(v), " ")
			}
			fmt.Fprint(&want, trace, " ", calls, " ")
			trace, calls = 0, 0
			loop := [2]int8{}
			if flag {
				loop = [2]int8{int8(row.wide), int8(row.wide)}
				count := 0
				for ; count < 3; loop[mark(1)]++ {
					count++
					if count == 1 {
						continue
					}
				}
				for i := 0; i < 3; loop[mark(2)]-- {
					i++
					if i == 2 {
						break
					}
				}
			}
			for _, v := range loop {
				fmt.Fprint(&want, uint64(v), " ")
			}
			fmt.Fprint(&want, trace, " ", calls, " \n")
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("sixteen reached/unreached rows: indexed steps trace 12, mixed paths 1234, for updates 1112 with continue/break exactly once; unreached branches have zero calls")
}
