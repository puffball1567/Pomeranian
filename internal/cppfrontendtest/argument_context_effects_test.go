package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

const argumentContextEffectsSource = `import cpp {Mark} from "variadic_order";
function Input<T extends comparable>(value:T,digit:int64):T{Mark(digit);return value;}
function Identity<T extends comparable>(value:T):T{Mark(4);return value;}
function Use<T extends comparable>(seed:T,values:Array<T>,callback:(value:T)=>T):T{return callback(arrayRead(values,0).value);}
function Row<T extends comparable>(seed:T,value:{left:T,right:T}):T{Mark(5);return value.right;}
function Observe(reached:boolean,seed:int64):[2]int64{if(reached){return [Use(Input(seed,1),[Input(seed+1,2),Input(seed+2,3)],Identity),Row(Input(seed,6),{right:Input(seed+2,7),left:Input(seed+1,8)})];}return [0,0];}
function result():int64{return 42;}`

func testArgumentContextEffects(t *testing.T) {
	data, err := generateCPPImport(t, argumentContextEffectsSource, sourcecompiler.Options{Emit: "kir", CPPBindings: traceFixtureCatalog(t)})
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
		t.Fatal("missing contextual argument observer")
	}
	h := fmt.Sprintf("\n#include <iostream>\nint main(){int reached;std::int64_t seed;while(std::cin>>reached>>seed){variadic_order::trace_value=0;variadic_order::call_count=0;for(auto v:%s(reached!=0,seed))std::cout<<v<<' ';std::cout<<variadic_order::trace()<<' '<<variadic_order::calls()<<'\\n';}}", symbol)
	var input, want strings.Builder
	for _, seed := range []int64{-1 << 63, -255, -1, 0, 1, 40, 127, 1<<63 - 1} {
		for _, reached := range []bool{false, true} {
			var trace, calls int64
			mark := func(digit int64) { trace = trace*10 + digit; calls++ }
			values := [2]int64{}
			if reached {
				inputValue := func(v, digit int64) int64 { mark(digit); return v }
				identity := func(v int64) int64 { mark(4); return v }
				use := func(_ int64, xs []int64, callback func(int64) int64) int64 { return callback(xs[0]) }
				a := inputValue(seed, 1)
				x := inputValue(seed+1, 2)
				y := inputValue(seed+2, 3)
				first := use(a, []int64{x, y}, identity)
				inputValue(seed, 6)
				right := inputValue(seed+2, 7)
				inputValue(seed+1, 8)
				mark(5)
				values = [2]int64{first, right}
			}
			fmt.Fprintln(&input, boolDigit(reached), seed)
			fmt.Fprintln(&want, values[0], values[1], trace, calls)
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"gcc", "O0", "O2", "asan", "lsan", "valgrind"})
	t.Log("sixteen reached/unreached signed-boundary rows: prior operands, array elements, callback invocation and source-order record fields trace 12346785/eight calls when reached, zero otherwise")
}
