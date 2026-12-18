package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

func testNestedStorageEffects(t *testing.T) {
	source := `import cpp {Mark} from "variadic_order";
 function Input(v:int64,d:int64):int64{Mark(d);return v;}
 function Keep(row:Array<int64>,i:int64):boolean{Mark(i+3);return i==0;}
 function Observe(flag:boolean,seed:int64):[4]int64{if(flag){const rows:Array<Array<int64>>=[[Input(seed,1)],[Input(seed+1,2)]];const selected=filter(rows,Keep);let item=arrayRead(selected,0).value;item=arrayWrite(item,0,Input(seed+2,5)).value;const changed=arrayWrite(selected,0,item).value;return [arrayRead(arrayRead(rows,0).value,0).value,arrayRead(arrayRead(rows,1).value,0).value,arrayRead(arrayRead(selected,0).value,0).value,arrayRead(arrayRead(changed,0).value,0).value];}return [0,0,0,0];}function result():int64{return 42;}`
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
		t.Fatal("missing storage effect observer")
	}
	h := fmt.Sprintf("\n#include <iostream>\nint main(){int flag;std::int64_t seed;while(std::cin>>flag>>seed){variadic_order::trace_value=0;variadic_order::call_count=0;for(auto v:%s(flag!=0,seed))std::cout<<v<<' ';std::cout<<variadic_order::trace()<<' '<<variadic_order::calls()<<'\\n';}}", symbol)
	var input, want strings.Builder
	for _, seed := range []int64{-1 << 63, -255, -1, 0, 1, 40, 127, 1<<63 - 1} {
		for _, flag := range []bool{false, true} {
			var trace, calls int64
			mark := func(d int64) { trace = trace*10 + d; calls++ }
			values := [4]int64{}
			if flag {
				in := func(v, d int64) int64 { mark(d); return v }
				rows := [][]int64{{in(seed, 1)}, {in(seed+1, 2)}}
				var selected [][]int64
				for i, row := range rows {
					mark(int64(i) + 3)
					if i == 0 {
						selected = append(selected, append([]int64(nil), row...))
					}
				}
				item := append([]int64(nil), selected[0]...)
				item[0] = in(seed+2, 5)
				changed := [][]int64{item}
				values = [4]int64{rows[0][0], rows[1][0], selected[0][0], changed[0][0]}
			}
			fmt.Fprintln(&input, boolDigit(flag), seed)
			fmt.Fprintln(&want, values[0], values[1], values[2], values[3], trace, calls)
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("sixteen reached/unreached signed-boundary rows: nested literals, indexed filter callbacks and independent inner/outer writes trace 12345/five calls when reached, zero otherwise")
}
