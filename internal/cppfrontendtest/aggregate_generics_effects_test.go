package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

const aggregateGenericEffectsSource = `import cpp {Mark} from "variadic_order";
function Source(value:int64,digit:int64):{value:int64}{Mark(digit);return {value:value};}
function Copy<V extends comparable>(value:V):V{Mark(3);return value;}
function Join<V extends comparable>(a:V,b:V):V{Mark(4);return a;}
function Empty<T extends comparable,U extends comparable={value:T}>(seed:T):Array<U>{Mark(5);return [];}
function Observe(flag:boolean,seed:int64):[2]int64{if(flag){const p=Join(Copy(Source(seed,1)),Source(seed+1,2));const values=append(Empty(p),{value:p});const callback=Copy<{value:{value:int64}}>;const copied=callback(arrayRead(values,0).value);return [p.value,copied.value.value];}return [0,0];}
function result():int64{return 42;}`

func testAggregateGenericEffects(t *testing.T) {
	data, err := generateCPPImport(t, aggregateGenericEffectsSource, sourcecompiler.Options{Emit: "kir", CPPBindings: traceFixtureCatalog(t)})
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
		t.Fatal("missing aggregate effect observer")
	}
	h := fmt.Sprintf("\n#include <iostream>\nint main(){int flag;std::int64_t seed;while(std::cin>>flag>>seed){variadic_order::trace_value=0;variadic_order::call_count=0;for(auto v:%s(flag!=0,seed))std::cout<<v<<' ';std::cout<<variadic_order::trace()<<' '<<variadic_order::calls()<<'\\n';}}", symbol)
	var input, want strings.Builder
	for _, seed := range []int64{-1 << 63, -255, -1, 0, 1, 40, 127, 1<<63 - 1} {
		for _, flag := range []bool{false, true} {
			var trace, calls int64
			mark := func(digit int64) { trace = trace*10 + digit; calls++ }
			result := [2]int64{}
			if flag {
				source := func(v, digit int64) handwrittenRecordCell[int64] { mark(digit); return handwrittenRecordCell[int64]{v} }
				copyCell := func(v handwrittenRecordCell[int64]) handwrittenRecordCell[int64] {
					mark(3)
					return handwrittenAggregateCopy(v)
				}
				a := copyCell(source(seed, 1))
				_ = source(seed+1, 2)
				mark(4)
				mark(5)
				values := append([]handwrittenRecordCell[handwrittenRecordCell[int64]]{}, handwrittenRecordCell[handwrittenRecordCell[int64]]{a})
				callback := func(v handwrittenRecordCell[handwrittenRecordCell[int64]]) handwrittenRecordCell[handwrittenRecordCell[int64]] {
					mark(3)
					return handwrittenAggregateCopy(v)
				}
				copied := callback(values[0])
				result = [2]int64{a.value, copied.value.value}
			}
			fmt.Fprintln(&input, boolDigit(flag), seed)
			fmt.Fprintln(&want, result[0], result[1], trace, calls)
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("sixteen reached/unreached rows: aggregate arguments, dependent empty containers and concrete callbacks trace 132453 with six calls; unreached paths make zero calls")
}
