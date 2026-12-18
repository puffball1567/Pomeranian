package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

func testCopyRecordEffects(t *testing.T) {
	source := `import cpp {Mark} from "variadic_order";` + strings.ReplaceAll(copyRecordHelpers(), "export ", "") + `
 function Input(value:int64,digit:int64):int64{Mark(digit);return value;}
 function CallbackValue(value:int64):int64{Mark(4);return value;}
 function Observe(flag:boolean,seed:int64):[4]int64{if(flag){const packet=Make(Input(seed,1),[Input(seed,2)],CallbackValue);const changed=Change(Reference(packet),Input(seed+1,3));return [Project(packet),Project(changed),arrayRead(packet.items,0).value,arrayRead(changed.items,0).value];}return [0,0,0,0];}
 function result():int64{return 42;}`
	// The shared fixture already declares Observe; rename that declaration only.
	source = strings.Replace(source, "function Observe<T", "function ObservePackets<T", 1)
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
		t.Fatal("missing copy-record observer")
	}
	h := fmt.Sprintf("\n#include <iostream>\nint main(){int flag;std::int64_t seed;while(std::cin>>flag>>seed){variadic_order::trace_value=0;variadic_order::call_count=0;for(auto v:%s(flag!=0,seed))std::cout<<v<<' ';std::cout<<variadic_order::trace()<<' '<<variadic_order::calls()<<'\\n';}}", symbol)
	var input, want strings.Builder
	for _, seed := range []int64{-1 << 63, -255, -1, 0, 1, 40, 127, 1<<63 - 1} {
		for _, flag := range []bool{false, true} {
			var trace, calls int64
			mark := func(digit int64) { trace = trace*10 + digit; calls++ }
			values := [4]int64{}
			if flag {
				in := func(v, d int64) int64 { mark(d); return v }
				callback := func(v int64) int64 { mark(4); return v }
				a := in(seed, 1)
				items := []int64{in(seed, 2)}
				original := handwrittenCopyPacket[int64]{items: items, run: callback, value: a}
				changed := handwrittenCopyPacket[int64]{items: append([]int64(nil), original.items...), run: original.run, value: original.value}
				replacement := in(seed+1, 3)
				changed.items[0] = replacement
				changed.value = replacement
				changed.run = func(v int64) int64 { return v }
				values = [4]int64{original.run(original.value), changed.run(changed.value), original.items[0], changed.items[0]}
			}
			fmt.Fprintln(&input, boolDigit(flag), seed)
			fmt.Fprintln(&want, values[0], values[1], values[2], values[3], trace, calls)
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("sixteen reached/unreached rows: field copies preserve source evaluation order, independent array mutation and callback replacement; reached trace 1234, four calls")
}
