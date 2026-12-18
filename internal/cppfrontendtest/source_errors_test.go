package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"math/rand"
	"strings"
	"testing"
)

const sourceErrorsSource = `
function Leaf(n:int64):void{
 const p=box(n);
 if(boxRead(p)<0){throw boxRead(p)-3;}
 if(n%5==0){throw n+11;}
}
function Middle(n:int64):void{const held=box(n+1);Leaf(n);boxRead(held);}
function Arg(n:int64):int64{return n*2;}
function Raise(a:int64,b:int64):void{throw a*3+b;}
function Recurse(n:int64):void{if(n<=0){throw n-17;}Recurse(n-1);}
function CycleB(n:int64):void{if(n>0){CycleA(n-1);}}
function CycleA(n:int64):void{if(n<0){throw n-13;}CycleB(n);}
function Evaluate(seed:int64):int64{
 let answer=seed*2;const outside=box(seed+7);
 try{const local=box(seed+1);Middle(seed);answer+=boxRead(local)+boxRead(outside);}
 catch(error:int64){const held=box(error+1);answer+=boxRead(held)*3;error+=2;answer+=error;}
 try{try{if(seed%3==0){throw seed-29;}}
 catch(error){if(error%2==0){throw error+5;}answer+=error;}}
 catch(error){answer+=error*7;}
 try{Raise(Arg(seed),Arg(seed+1));}catch(error){answer+=error;}
 try{Recurse(3);}catch(error){answer+=error;}
 try{CycleA(seed%3-1);}catch(error){answer+=error;}
 return answer+boxRead(outside);
}
function result():int64{return Evaluate(7);}`

// Explicit error/status returns provide an independent Go model: no native or
// Go process crash, and no dependence on the generated C++ exception machinery.
func handwrittenSourceErrors(seed int64) int64 {
	answer := seed * 2
	var code int64
	raised := false
	if seed < 0 {
		code = seed - 3
		raised = true
	} else if seed%5 == 0 {
		code = seed + 11
		raised = true
	}
	if raised {
		answer += (code+1)*3 + code + 2
	} else {
		answer += seed + 1 + seed + 7
	}
	if seed%3 == 0 {
		e := seed - 29
		if e%2 == 0 {
			answer += (e + 5) * 7
		} else {
			answer += e
		}
	}
	answer += seed*8 + 2
	answer -= 17
	if n := seed%3 - 1; n < 0 {
		answer += n - 13
	}
	return answer + seed + 7
}

func sourceErrorNative(t *testing.T, source string) (kir.Module, []byte) {
	t.Helper()
	m := taskSourceModule(t, source)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	return m, cpp
}
func TestCPPFrontendSourceErrorsDifferential(t *testing.T) {
	m, cpp := sourceErrorNative(t, sourceErrorsSource)
	var evaluate string
	throwing := map[string]bool{}
	for _, f := range m.Functions {
		throwing[f.Name] = f.Throws
		if f.Name == "Evaluate" {
			evaluate = f.Symbol
		}
	}
	for _, name := range []string{"Leaf", "Middle", "Raise", "Recurse", "CycleA", "CycleB"} {
		if !throwing[name] {
			t.Fatal("lost escaping effect", name)
		}
	}
	if throwing["Evaluate"] || throwing["Arg"] || evaluate == "" {
		t.Fatal("caught effects leaked into public function")
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n)std::cout<<%s(n)<<'\\n';}\n", evaluate))...)
	checkNativeOwnerProgram(t, cpp)
	seeds := []int64{-999, -5, -1, 0, 1, 5, 999}
	rng := rand.New(rand.NewSource(381596))
	for i := 0; i < 250; i++ {
		seeds = append(seeds, int64(rng.Intn(20001)-10000))
	}
	var input, want strings.Builder
	for _, seed := range seeds {
		fmt.Fprintln(&input, seed)
		fmt.Fprintln(&want, handwrittenSourceErrors(seed))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d inputs per executed mode match independent handwritten Go error/status propagation", len(seeds))
}

func TestCPPFrontendSourceErrorsScalarExtrema(t *testing.T) {
	m, cpp := sourceErrorNative(t, `function Raise(n:int64):void{throw n;}function Echo(n:int64):int64{try{Raise(n);return 17;}catch(code:int64){return code;}}function result():int64{return Echo(0);}`)
	var echo string
	for _, f := range m.Functions {
		if f.Name == "Echo" {
			echo = f.Symbol
		}
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n)std::cout<<%s(n)<<'\\n';}\n", echo))...)
	checkNativeOwnerProgram(t, cpp)
	input := "-9223372036854775808\n-1\n0\n1\n9223372036854775807\n"
	checkMapNativeModes(t, cpp, input, input, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
