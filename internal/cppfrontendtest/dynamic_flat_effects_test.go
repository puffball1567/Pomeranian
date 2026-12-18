package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

func testDynamicFlatEffects(t *testing.T) {
	source := `import cpp {Mark} from "variadic_order";
 function Rows(seed:int64):Array<Array<int64>>{Mark(1);return [[seed],[],[seed+1]];}
 function Mixed(seed:int64):[2]Array<[1]Array<int64>>{Mark(2);return [[[[seed]]],[[[seed+1]]]];}
 function Empty():Array<[0]int64>{Mark(3);return [[],[]];}
 function Input(v:int64,d:int64):int64{Mark(d);return v;}
 function Discard():Array<Array<int64>>{Mark(9);return [[],[]];}
 function Observe(flag:boolean,seed:int64):[8]int64{if(flag){const a=flat(Rows(seed));const b=flat(Mixed(seed),3);const empty=flat(Empty());const offset=seed+2;const expanded=flatMap([Input(seed,4),Input(seed+1,5)],(v:int64,i:int64):Array<int64>=>{Mark(7+i);return [v,offset];});flat(Discard());return [arrayRead(a,0).value,arrayRead(a,1).value,arrayRead(b,0).value,arrayRead(b,1).value,len(empty),arrayRead(expanded,0).value,arrayRead(expanded,3).value,seed];}return [0,0,0,0,0,0,0,0];}function result():int64{return 42;}`
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", CPPBindings: traceFixtureCatalog(t)})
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
		t.Fatal("missing flatten observer")
	}
	h := fmt.Sprintf("\n#include <iostream>\nint main(){int flag;std::int64_t seed;while(std::cin>>flag>>seed){variadic_order::trace_value=0;variadic_order::call_count=0;for(auto v:%s(flag!=0,seed))std::cout<<v<<' ';std::cout<<variadic_order::trace()<<' '<<variadic_order::calls()<<'\\n';}}", symbol)
	var input, want strings.Builder
	for _, seed := range []int64{-1 << 63, -255, -1, 0, 1, 40, 127, 1<<63 - 1} {
		for _, flag := range []bool{false, true} {
			var trace, calls int64
			mark := func(d int64) { trace = trace*10 + d; calls++ }
			values := [8]int64{}
			if flag {
				mark(1)
				rows := [][]int64{{seed}, {}, {seed + 1}}
				var a []int64
				for _, row := range rows {
					a = append(a, row...)
				}
				mark(2)
				b := []int64{seed, seed + 1}
				mark(3)
				offset := seed + 2
				in := func(v, d int64) int64 { mark(d); return v }
				source := [2]int64{in(seed, 4), in(seed+1, 5)}
				var expanded []int64
				for i, v := range source {
					mark(7 + int64(i))
					expanded = append(expanded, v, offset)
				}
				mark(9)
				values = [8]int64{a[0], a[1], b[0], b[1], 0, expanded[0], expanded[3], seed}
			}
			fmt.Fprintln(&input, boolDigit(flag), seed)
			for _, v := range values {
				fmt.Fprint(&want, v, " ")
			}
			fmt.Fprintln(&want, trace, calls)
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("sixteen reached/unreached rows: dynamic and mixed-depth inputs, zero-width rows, captured fixed flatMap chunks and discarded empty results trace 12345789/eight calls when reached, zero otherwise")
}
