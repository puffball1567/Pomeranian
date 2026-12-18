package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

const symbolicReferenceEffectsSource = `import cpp {Mark} from "variadic_order";
function Input<T extends comparable>(value:T,digit:int64):T{Mark(digit);return value;}
function Callback<T extends comparable>(value:T):T{Mark(3);return value;}
function Factory<T extends comparable>(seed:T):(value:T)=>T{Mark(1);return Callback<T>;}
function Apply<T extends comparable>(callback:(value:T)=>T,value:T):T{Mark(4);return callback(value);}
function Run<T extends comparable>(a:T,b:T):[2]T{const apply=Apply<T>;const first=apply(Factory(a),Input(a,2));const factory:(seed:T)=>(value:T)=>T=Factory;const callback=factory(Input(b,5));return [first,callback(Input(b,6))];}
function Observe(flag:boolean,seed:int64):[2]int64{if(flag){return Run(seed,seed+1);}return [0,0];}
function result():int64{return 42;}`

func testSymbolicReferenceEffects(t *testing.T) {
	data, err := generateCPPImport(t, symbolicReferenceEffectsSource, sourcecompiler.Options{Emit: "kir", CPPBindings: traceFixtureCatalog(t)})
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
		t.Fatal("missing generic reference effect observer")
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
				factory := func(int64) func(int64) int64 { mark(1); return callback }
				inputValue := func(v, digit int64) int64 { mark(digit); return v }
				apply := func(cb func(int64) int64, v int64) int64 { mark(4); return cb(v) }
				fn := factory(seed)
				a := apply(fn, inputValue(seed, 2))
				returned := factory(inputValue(seed+1, 5))
				values = [2]int64{a, returned(inputValue(seed+1, 6))}
			}
			fmt.Fprintln(&input, boolDigit(flag), seed)
			fmt.Fprintln(&want, values[0], values[1], trace, calls)
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("sixteen reached/unreached rows: scoped generic references, contextual higher-order factories and actual arguments trace 12435163 with eight calls; unreached paths make zero calls")
}
