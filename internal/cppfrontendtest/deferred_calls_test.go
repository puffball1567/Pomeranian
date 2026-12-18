package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math/rand"
	"os"
	"strings"
	"testing"
)

const deferredCallsSource = `import cpp {Record,Pair,Empty,Next} from "output";
function Cleanup(n:int64):void{Record(n);}
function Flag(n:int64,b:boolean):void{Pair(n,b);}
function Defaults(n:int64=Next(18)):void{Record(n);}
function Handled(n:int64):void{try{throw n;}catch(e){Record(e+80);}}
function Raise(n:int64):void{const owned=box(n);defer Cleanup(boxRead(owned)+40);defer Empty();defer Handled(n+1);if(n<0){throw n;}Record(n+41);}
function Evaluate(seed:int64):int64{
 let n=seed;const p=box(seed+4);
 defer Cleanup(boxRead(p));const moved=p;
 defer Flag(n,n%2==0);defer Cleanup(Next(seed));defer Pair(Next(seed+1),seed%2==0&&Next(seed+2)%2==0);defer Defaults();n+=9;
 {defer Cleanup(n+1);defer Cleanup(n+2);Record(n+3);}
 for(let i=0;i<4;i+=1){defer Cleanup(i+20);if(i==1){continue;}if(seed%3==0&&i==2){break;}Record(i+30);}
 outer:for(let j=0;j<3;j+=1){defer Cleanup(j+1000);for(let k=0;k<2;k+=1){defer Cleanup(k+1100);if(seed%2==0&&k==0){continue outer;}if(j==1){break outer;}Record(j+k+1200);}}
 switch(seed%2){case 0:{defer Cleanup(55);break;}default:{defer Cleanup(56);}}
 try{defer Cleanup(60);Raise(seed);Record(61);}catch(e){defer Cleanup(62);Record(e-1);}
 const value=boxRead(moved);
 if(seed%5==0){defer Cleanup(70);return Next(value);}
 return Next(n)+value;
}
function result():int64{return Evaluate(1);}`

func deferredCatalog(t *testing.T) string {
	t.Helper()
	var bindings []outBinding
	for _, f := range []struct {
		name, symbol string
		params       []kir.Value
		result       kir.Type
	}{
		{"Record", "record", []kir.Value{{Name: "n", Type: kir.TypeI64}}, kir.TypeVoid},
		{"Pair", "pair", []kir.Value{{Name: "n", Type: kir.TypeI64}, {Name: "flag", Type: kir.TypeBool}}, kir.TypeVoid},
		{"Empty", "empty", nil, kir.TypeVoid},
		{"Next", "next", []kir.Value{{Name: "n", Type: kir.TypeI64}}, kir.TypeI64},
	} {
		bindings = append(bindings, outBinding{Name: f.name, Parameters: f.params, Result: f.result, Contract: kir.ForeignCPP{Header: "deferred_trace.hpp", Symbol: "deferred_fixture::" + f.symbol, Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Synchronous scalar-only trace fixture; no allocation, pointer retention or native exceptions."}})
	}
	return writeOutCatalog(t, bindings)
}

func deferredNative(t *testing.T, source string) (kir.Module, []byte) {
	t.Helper()
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", CPPBindings: deferredCatalog(t)})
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
	header, err := os.ReadFile("testdata/deferred_trace.hpp")
	if err != nil {
		t.Fatal(err)
	}
	cpp = []byte(strings.ReplaceAll(string(cpp), `#include "deferred_trace.hpp"`, strings.TrimPrefix(string(header), "#pragma once\n")))
	return m, cpp
}

// Go defer is function-scoped. Explicit small functions below model each
// Pomeranian lexical scope, while errors use status returns rather than panic.
func handwrittenDeferredCalls(seed int64) (answer int64, hash, count uint64) {
	record := func(v int64) { hash = hash*131 + uint64(v); count++ }
	pair := func(n int64, b bool) {
		record(n)
		if b {
			record(901)
		} else {
			record(900)
		}
	}
	empty := func() { record(313) }
	next := func(n int64) int64 { record(n + 100); return n + 1 }
	raise := func(n int64) bool {
		defer record(n + 40)
		defer empty()
		defer record(n + 81)
		if n < 0 {
			return true
		}
		record(n + 41)
		return false
	}
	func() {
		n := seed
		defer record(seed + 4)
		defer pair(n, n%2 == 0)
		defer record(next(seed))
		defer pair(next(seed+1), seed%2 == 0 && next(seed+2)%2 == 0)
		defer func() { record(next(18)) }()
		n += 9
		func() { defer record(n + 1); defer record(n + 2); record(n + 3) }()
		for i := int64(0); i < 4; i++ {
			stop := seed%3 == 0 && i == 2
			func() {
				defer record(i + 20)
				if i == 1 || stop {
					return
				}
				record(i + 30)
			}()
			if stop {
				break
			}
		}
		for j := int64(0); j < 3; j++ {
			route := func() int {
				defer record(j + 1000)
				for k := int64(0); k < 2; k++ {
					route := func() int {
						defer record(k + 1100)
						if seed%2 == 0 && k == 0 {
							return 1
						}
						if j == 1 {
							return 2
						}
						record(j + k + 1200)
						return 0
					}()
					if route != 0 {
						return route
					}
				}
				return 0
			}()
			if route == 2 {
				break
			}
		}
		func() {
			if seed%2 == 0 {
				defer record(55)
			} else {
				defer record(56)
			}
		}()
		raised := func() bool {
			defer record(60)
			if raise(seed) {
				return true
			}
			record(61)
			return false
		}()
		if raised {
			func() { defer record(62); record(seed - 1) }()
		}
		if seed%5 == 0 {
			defer record(70)
			answer = next(seed + 4)
			return
		}
		answer = next(n) + seed + 4
	}()
	return
}

func TestCPPFrontendDeferredCallsDifferential(t *testing.T) {
	m, cpp := deferredNative(t, deferredCallsSource)
	var target string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			target = f.Symbol
		}
	}
	if target == "" {
		t.Fatal("missing evaluation function")
	}
	cpp = append(cpp, []byte(fmt.Sprintf(`
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n){deferred_fixture::hash=0;deferred_fixture::count=0;auto result=%s(n);std::cout<<result<<' '<<deferred_fixture::hash<<' '<<deferred_fixture::count<<'\n';}}
`, target))...)
	checkNativeOwnerProgram(t, cpp)
	seeds := []int64{-999, -5, -1, 0, 1, 5, 999}
	rng := rand.New(rand.NewSource(843791))
	for i := 0; i < 250; i++ {
		seeds = append(seeds, int64(rng.Intn(20001)-10000))
	}
	var input, want strings.Builder
	for _, n := range seeds {
		fmt.Fprintln(&input, n)
		a, h, c := handwrittenDeferredCalls(n)
		fmt.Fprintln(&want, a, h, c)
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d handwritten Go rows per active native mode; trace includes registration, LIFO, scopes, loops, return and handled unwind", len(seeds))
}
