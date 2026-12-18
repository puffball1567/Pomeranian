package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

func testArrayReadEffects(t *testing.T) {
	source := `import cpp {Mark} from "variadic_order";
 function Pair(seed:int64,d:int64):[2]int64{Mark(d);return [seed,seed+1];}
 function Record(seed:int64):{rows:[2][2]int64}{Mark(5);return {rows:[[seed,seed+1],[seed+2,seed+3]]};}
 function Index():int64{Mark(6);return 0;}
 function Observe(flag:boolean,seed:int64):[12]int64{if(flag){const local=[seed,seed+1];const joined=concat(Pair(seed,1),Pair(seed+1,2));const early=concat(local,Pair(seed+2,3));const late=concat(Pair(seed+3,4),local);const temporary=flat(Record(seed).rows);const indexed=flat([[[seed,seed+1],[seed+2,seed+3]]][Index()]);return [joined[0],joined[3],early[0],early[3],late[0],late[3],temporary[0],temporary[3],indexed[0],indexed[3],len(repeat(Record(seed).rows,0)),len(slice(Record(seed).rows,0,0))];}return [0,0,0,0,0,0,0,0,0,0,0,0];}function result():int64{return 42;}`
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
		t.Fatal("missing staging observer")
	}
	h := fmt.Sprintf("\n#include <iostream>\nint main(){int flag;std::int64_t seed;while(std::cin>>flag>>seed){variadic_order::trace_value=0;variadic_order::call_count=0;for(auto v:%s(flag!=0,seed))std::cout<<v<<' ';std::cout<<variadic_order::trace()<<' '<<variadic_order::calls()<<'\\n';}}", symbol)
	var input, want strings.Builder
	for _, seed := range []int64{-1 << 63, -255, -1, 0, 1, 40, 127, 1<<63 - 1} {
		for _, flag := range []bool{false, true} {
			var trace, calls int64
			mark := func(d int64) { trace = trace*10 + d; calls++ }
			values := [12]int64{}
			if flag {
				pair := func(v, d int64) [2]int64 { mark(d); return [2]int64{v, v + 1} }
				a, b := pair(seed, 1), pair(seed+1, 2)
				early := pair(seed+2, 3)
				late := pair(seed+3, 4)
				record := func() [2][2]int64 { mark(5); return [2][2]int64{{seed, seed + 1}, {seed + 2, seed + 3}} }
				temporary := record()
				mark(6)
				indexed := [2][2]int64{{seed, seed + 1}, {seed + 2, seed + 3}}
				record()
				record()
				values = [12]int64{a[0], b[1], seed, early[1], late[0], seed + 1, temporary[0][0], temporary[1][1], indexed[0][0], indexed[1][1], 0, 0}
			}
			fmt.Fprintln(&input, boolDigit(flag), seed)
			for _, v := range values {
				fmt.Fprint(&want, v, " ")
			}
			fmt.Fprintln(&want, trace, calls)
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("sixteen reached/unreached rows: ordered concat calls, temporary fields, checked index results and empty repeat/slice retain trace 12345655/eight calls when reached, zero otherwise")
}
