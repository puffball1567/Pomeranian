package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

const genericRecordEffectsSource = `import cpp {Mark} from "variadic_order";
function Tagged(value:int64,digit:int64):{value:int64}{Mark(digit);return {value:value};}
function Join<T extends comparable>(a:{value:T},b:{value:T}):{left:T,right:T}{Mark(3);return {left:a.value,right:b.value};}
function Cell<T extends comparable>(p:{value:T}):{value:T}{Mark(4);return p;}
function Observe(flag:boolean,seed:int64):[3]int64{if(flag){const pair=Join(Tagged(seed,1),Tagged(seed+1,2));const callback:(p:{value:int64})=>{value:int64}=Cell;const copied=callback(Tagged(seed+2,5));return [pair.left,pair.right,copied.value];}return [0,0,0];}
function result():int64{return 42;}`

func testGenericRecordEffects(t *testing.T) {
	data, err := generateCPPImport(t, genericRecordEffectsSource, sourcecompiler.Options{Emit: "kir", CPPBindings: traceFixtureCatalog(t)})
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
		t.Fatal("missing effect observer")
	}
	h := fmt.Sprintf("\n#include <iostream>\nint main(){int flag;std::int64_t seed;while(std::cin>>flag>>seed){variadic_order::trace_value=0;variadic_order::call_count=0;for(auto v:%s(flag!=0,seed))std::cout<<v<<' ';std::cout<<variadic_order::trace()<<' '<<variadic_order::calls()<<'\\n';}}", symbol)
	var input, want strings.Builder
	for _, seed := range []int64{-1 << 63, -255, -1, 0, 1, 40, 127, 1<<63 - 1} {
		for _, flag := range []bool{false, true} {
			var trace, calls int64
			mark := func(digit int64) { trace = trace*10 + digit; calls++ }
			values := [3]int64{}
			if flag {
				tagged := func(value, digit int64) handwrittenRecordCell[int64] {
					mark(digit)
					return handwrittenRecordCell[int64]{value}
				}
				a, b := tagged(seed, 1), tagged(seed+1, 2)
				mark(3)
				pair := handwrittenRecordPair[int64, int64]{a.value, b.value}
				cell := func(p handwrittenRecordCell[int64]) handwrittenRecordCell[int64] { mark(4); return p }
				copied := cell(tagged(seed+2, 5))
				values = [3]int64{pair.first, pair.second, copied.value}
			}
			fmt.Fprintln(&input, flag, seed)
			// The native harness reads a numeric flag.
			fmt.Fprintln(&want, values[0], values[1], values[2], trace, calls)
		}
	}
	in := strings.NewReplacer("false ", "0 ", "true ", "1 ").Replace(input.String())
	checkMapNativeModes(t, append(cpp, []byte(h)...), in, want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("sixteen reached/unreached rows: record argument evaluation and generic callback dispatch trace 12354 with five calls; unreached paths make zero calls")
}
