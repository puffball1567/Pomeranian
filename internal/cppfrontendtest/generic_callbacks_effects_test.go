package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

const genericCallbackEffectsSource = `import cpp {Mark} from "variadic_order";
function Input(value:int64,digit:int64):int64{Mark(digit);return value;}
function Callback(value:int64):int64{Mark(3);return value;}
function Get():(value:int64)=>int64{Mark(1);return Callback;}
function Apply<T extends comparable>(callback:(value:T)=>T,value:T):T{return callback(value);}
function Retain<T extends comparable>(callback:(value:T)=>T):(value:T)=>T{Mark(5);return callback;}
function Notify<T extends comparable>(callback:(value:T)=>void,value:T):void{callback?.(value);}
function VoidCallback(value:int64):void{Mark(7);}
function Observe(flag:boolean,seed:int64):[2]int64{if(flag){const a=Apply(Get(),Input(seed,2));const b=Retain(Get())(Input(seed+1,4));const missing:(value:int64)=>void=null;Notify(missing,Input(seed,6));Notify(VoidCallback,Input(seed,8));return [a,b];}return [0,0];}
function result():int64{return 42;}`

func testGenericCallbackEffects(t *testing.T) {
	data, err := generateCPPImport(t, genericCallbackEffectsSource, sourcecompiler.Options{Emit: "kir", CPPBindings: traceFixtureCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	header, err := os.ReadFile("testdata/variadic_order.hpp")
	if err != nil {
		t.Fatal(err)
	}
	cpp = []byte(strings.ReplaceAll(string(cpp), `#include "variadic_order.hpp"`, strings.TrimPrefix(string(header), "#pragma once\n")))
	var symbol string
	for _, f := range m.Functions {
		if f.Name == "Observe" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing callback effect observer")
	}
	h := fmt.Sprintf("\n#include <iostream>\nint main(){int flag;std::int64_t seed;while(std::cin>>flag>>seed){variadic_order::trace_value=0;variadic_order::call_count=0;for(auto v:%s(flag!=0,seed))std::cout<<v<<' ';std::cout<<variadic_order::trace()<<' '<<variadic_order::calls()<<'\\n';}}", symbol)
	var input, want strings.Builder
	for _, seed := range []int64{-1 << 63, -255, -1, 0, 1, 40, 127, 1<<63 - 1} {
		for _, flag := range []bool{false, true} {
			var trace, calls int64
			mark := func(digit int64) { trace = trace*10 + digit; calls++ }
			values := [2]int64{}
			if flag {
				callback := func(v int64) int64 { mark(3); return v }
				get := func() func(int64) int64 { mark(1); return callback }
				inputValue := func(v, digit int64) int64 { mark(digit); return v }
				fn := get()
				a := handwrittenCallbackApply(fn, inputValue(seed, 2))
				retained := get()
				mark(5)
				b := retained(inputValue(seed+1, 4))
				notify := func(fn func(int64), v int64) {
					if fn != nil {
						fn(v)
					}
				}
				notify(nil, inputValue(seed, 6))
				notify(func(int64) { mark(7) }, inputValue(seed, 8))
				values = [2]int64{a, b}
			}
			fmt.Fprintln(&input, boolDigit(flag), seed)
			fmt.Fprintln(&want, values[0], values[1], trace, calls)
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("sixteen reached/unreached rows: callee factories, returned callbacks, actual arguments and optional void callbacks trace 1231543687 with ten calls; unreached paths make zero calls")
}
