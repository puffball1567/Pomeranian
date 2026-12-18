package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

const genericCollectionEffectsSource = `import cpp {Mark} from "variadic_order";
function Input<T extends signedInteger>(seed:T,empty:boolean):Array<T>{Mark(1);if(empty){return [];}return [seed,seed+T(1)];}
function Seed<T extends signedInteger>(seed:T):T{Mark(2);return seed;}
function Step<T extends signedInteger>(a:T,v:T,i:int64):T{Mark(3);return a*T(7)+v+T(i);}
function Fold<T extends signedInteger>(seed:T,empty:boolean):[2]T{return [reduce(Input(seed,empty),Step<T>,Seed(seed)),reduceRight(Input(seed,empty),Step<T>,Seed(seed))];}
function Observe(reached:boolean,empty:boolean,seed:int64):[2]int64{if(reached){return Fold(seed,empty);}return [0,0];}
function result():int64{return 42;}`

func testGenericCollectionEffects(t *testing.T) {
	data, err := generateCPPImport(t, genericCollectionEffectsSource, sourcecompiler.Options{Emit: "kir", CPPBindings: traceFixtureCatalog(t)})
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
		t.Fatal("missing generic collection effect observer")
	}
	h := fmt.Sprintf("\n#include <iostream>\nint main(){int reached,empty;std::int64_t seed;while(std::cin>>reached>>empty>>seed){variadic_order::trace_value=0;variadic_order::call_count=0;for(auto v:%s(reached!=0,empty!=0,seed))std::cout<<v<<' ';std::cout<<variadic_order::trace()<<' '<<variadic_order::calls()<<'\\n';}}", symbol)
	var input, want strings.Builder
	for _, seed := range []int64{-1 << 63, -255, -1, 0, 1, 40, 127, 1<<63 - 1} {
		for _, empty := range []bool{false, true} {
			for _, reached := range []bool{false, true} {
				var trace, calls int64
				mark := func(digit int64) { trace = trace*10 + digit; calls++ }
				values := [2]int64{}
				if reached {
					inputValues := func() []int64 {
						mark(1)
						if empty {
							return nil
						}
						return []int64{seed, seed + 1}
					}
					initial := func() int64 { mark(2); return seed }
					step := func(a, v, i int64) int64 { mark(3); return a*7 + v + i }
					xs := inputValues()
					a := initial()
					for i, v := range xs {
						a = step(a, v, int64(i))
					}
					ys := inputValues()
					b := initial()
					for i := len(ys) - 1; i >= 0; i-- {
						b = step(b, ys[i], int64(i))
					}
					values = [2]int64{a, b}
				}
				fmt.Fprintln(&input, boolDigit(reached), boolDigit(empty), seed)
				fmt.Fprintln(&want, values[0], values[1], trace, calls)
			}
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"gcc", "O0", "O2", "asan", "lsan", "valgrind"})
	t.Log("thirty-two reached/unreached and empty/nonempty rows: input/callback/seed order and forward/reverse indices match handwritten Go; traces 12331233/eight calls or 1212/four calls when reached, zero otherwise")
}
