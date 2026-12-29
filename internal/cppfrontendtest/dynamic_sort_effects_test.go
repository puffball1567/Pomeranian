package cppfrontendtest

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

const dynamicSortEffectsSource = `
function Mark(n:int64):int64{return n;}
function Trace():uint64{return 0;}
function Reset():void{}
function Input(n:int64):Array<int64>{Mark(1);const values:Array<int64> = [3,1,3,0,2];return slice(values,0,n);}
function Inconsistent(a:int64,b:int64):int64{Mark(a+4);Mark(b+4);return Trace()%uint64(3)==uint64(0)?0:(Trace()%uint64(2)==uint64(0)?-1:1);}
function Key(v:int64,i:int64):boolean{Mark(v+4);return i%2==0;}
function CompareTrace(n:int64):uint64{Reset();toSorted(Input(n),Mark(2)==2?Inconsistent:Inconsistent);return Trace();}
function KeyTrace(n:int64):uint64{Reset();toSortedBy(Input(n),Mark(2)==2?Key:Key);return Trace();}
function DiscardStrings(n:int64):int64{
 const base:Array<string> = ["owned\0🐱-012345678901234567890","", "tail-012345678901234567890"];
 const xs=slice(base,0,n);
 toSorted(xs,(a:string,b:string):int8=>a<b?-1:(a>b?1:0));
 toSortedBy(xs,(v:string):string=>v+"owned-key-012345678901234567890");
 return len(arrayRead(xs,0).value)+xs.length;
}
function Large(n:int64):int64{
 let xs:Array<int64> = [];for(let i=0;i<n;i++){xs=append(xs,n-i);}
 const ascending=toSorted(xs,(a:int64,b:int64):int64=>a<b?-1:(a>b?1:0));
 const keyed=toSortedBy(xs,(v:int64,i:int64):int8=>int8(i));
 let hash:uint64=0;for(const v of ascending){hash=hash*7+uint64(v);}for(const v of keyed){hash=hash*7+uint64(v);}
 return int64(hash+uint64(arrayRead(xs,0).value));
}
function result():int64{return 0;}`

func testDynamicSortEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, dynamicSortEffectsSource)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n)std::cout<<%s(n)<<' '<<%s(n)<<' '<<%s(n)<<'\\n';}\n", symbols["CompareTrace"], symbols["KeyTrace"], symbols["DiscardStrings"])
	cpp = append(cpp, []byte(harness)...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	for i := 0; i < 126; i++ {
		n := i % 6
		fmt.Fprintln(&input, n)
		values := []int64{3, 1, 3, 0, 2}
		values = values[:n]
		trace := uint64(12)
		mark := func(n int64) { trace = trace*10 + uint64(n) }
		mergeCompareReference(values, func(a, b int64) int64 {
			mark(a + 4)
			mark(b + 4)
			if trace%3 == 0 {
				return 0
			}
			if trace%2 == 0 {
				return -1
			}
			return 1
		})
		compare := trace
		trace = 12
		for _, v := range values {
			mark(v + 4)
		}
		length := min(n, 3)
		score := length
		if length > 0 {
			score += len("owned\x00🐱-012345678901234567890")
		}
		fmt.Fprintln(&want, compare, trace, score)
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("126 repeated rows (six distinct lengths): bounded contradictory/stateful comparisons, eager callback choice, once-only keys and discarded string results")
}

func testDynamicSortRunBoundaries(t *testing.T) {
	m := floatingClassificationModule(t, dynamicSortEffectsSource)
	cpp, err := kirCPPForDynamicSort(m, "Large")
	if err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	lengths := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 15, 16, 17, 31, 32, 33, 257, 4097}
	for _, n := range lengths {
		fmt.Fprintln(&input, n)
		a := make([]int64, n)
		for i := range a {
			a[i] = int64(n - i)
		}
		indices := make([]int, n)
		for i := range indices {
			indices[i] = i
		}
		sort.SliceStable(indices, func(i, j int) bool { return int8(indices[i]) < int8(indices[j]) })
		hash := int64(0)
		for i := 1; i <= n; i++ {
			hash = hash*7 + int64(i)
		}
		for _, i := range indices {
			hash = hash*7 + a[i]
		}
		if n > 0 {
			hash += a[0]
		}
		fmt.Fprintln(&want, hash)
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d run-boundary lengths, including 0/1, odd/power-of-two boundaries, wrapping int8 keys and 4097 elements", len(lengths))
}
