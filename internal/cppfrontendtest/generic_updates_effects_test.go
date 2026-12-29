package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

const genericUpdateEffectsSource = `import cpp {Mark} from "variadic_order";
function Index(digit:int64):int64{Mark(digit);return 0;}
function Right<T extends number>(value:T):T{Mark(3);return value;}
function Apply<T extends number>(a:T,b:T):[2]T{let xs:[2][2]T=[[a,a],[a,a]];xs[Index(1)][Index(2)]+=Right(b);return xs[0];}
function Mixed<T extends number>(a:T,b:T):[2]T{let state={values:[[a,a],[a,a]]};state.values[Index(1)][Index(2)]+=Right(b);return state.values[0];}
function Checked<T extends integer>(a:T,b:T):T{return checkedAdd(a,b).value;}
function Saturated<T extends integer>(a:T,b:T):T{return saturatingAdd(a,b);}
function ObserveApply(flag:boolean):[2]int64{if(flag){return Apply<int64>(10,20);}return [0,0];}
function ObserveMixed(flag:boolean):[2]int64{if(flag){return Mixed<int64>(10,20);}return [0,0];}
function ObserveChecked(flag:boolean):int64{return flag?Checked(Mark(1),Mark(2)):0;}
function ObserveSaturated(flag:boolean):int64{return flag?Saturated(Mark(1),Mark(2)):0;}
function result():int64{return ObserveChecked(true);}`

func genericUpdateEffectsModule(t *testing.T) kir.Module {
	t.Helper()
	data, err := generateCPPImport(t, genericUpdateEffectsSource, sourcecompiler.Options{Emit: "kir", CPPBindings: traceFixtureCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := kir.EmitCPP(m); err != nil {
		t.Fatal(err)
	}
	return m
}

func testGenericUpdateEffects(t *testing.T) {
	m := genericUpdateEffectsModule(t)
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
	h.WriteString("\n#include <iostream>\nint main(){int flag;while(std::cin>>flag){")
	for i, name := range []string{"ObserveApply", "ObserveMixed", "ObserveChecked", "ObserveSaturated"} {
		fmt.Fprintf(&h, "{variadic_order::trace_value=0;variadic_order::call_count=0;const auto v=%s(flag!=0);", functions[name].Symbol)
		if i < 2 {
			h.WriteString("for(const auto x:v)std::cout<<x<<' ';")
		} else {
			h.WriteString("std::cout<<v<<' ';")
		}
		h.WriteString("std::cout<<variadic_order::trace()<<' '<<variadic_order::calls()<<' ';}")
	}
	h.WriteString("std::cout<<'\\n';}}")
	for _, flag := range []bool{false, true, false, true} {
		fmt.Fprintln(&input, boolDigit(flag))
		for _, value := range handwrittenGenericUpdateEffects(flag) {
			fmt.Fprint(&want, value, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("generic indexed/mixed writes trace selectors then RHS as 123 once; checked/saturating call actuals trace 12 once; unreached branches have zero calls")
}

func handwrittenGenericUpdateEffects(flag bool) []int64 {
	var out []int64
	for i := 0; i < 4; i++ {
		var trace, calls int64
		mark := func(digit int64) int64 { trace = trace*10 + digit; calls++; return digit }
		if i < 2 {
			var result [2]int64
			if flag {
				index := func(digit int64) int { mark(digit); return 0 }
				right := func(value int64) int64 { mark(3); return value }
				values := [2][2]int64{{10, 10}, {10, 10}}
				values[index(1)][index(2)] += right(20)
				result = values[0]
			}
			out = append(out, result[0], result[1])
		} else {
			var result int64
			if flag {
				left, right := mark(1), mark(2)
				result = left + right // Both checked and saturated sums fit int64.
			}
			out = append(out, result)
		}
		out = append(out, trace, calls)
	}
	return out
}
