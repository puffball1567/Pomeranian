package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendBorrowedInferenceAllocations(t *testing.T) {
	checkBorrowedInferenceAllocations(t, borrowedInferenceScalar)
}

func checkBorrowedInferenceAllocations(t *testing.T, source string) {
	t.Helper()
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "Exercise" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing borrowed-array evaluator")
	}
	want := uint64(1469598103934665603)
	for n := int64(0); n < 1024; n++ {
		for _, v := range borrowedInferenceExercise(n) {
			want = (want ^ uint64(v)) * 1099511628211
		}
	}
	probe := fmt.Sprintf(`
#include <cstdlib>
#include <cstdio>
#include <new>
static std::size_t allocations=0,releases=0,peak=0;
static constexpr bool check_counts=true;
static void CountAllocation(){++allocations;const auto live=allocations-releases;if(live>peak)peak=live;}
[[gnu::noinline]] void* operator new(std::size_t n){if(void* p=std::malloc(n?n:1)){CountAllocation();return p;}throw std::bad_alloc();}
[[gnu::noinline]] void* operator new(std::size_t n,const std::nothrow_t&) noexcept{if(void* p=std::malloc(n?n:1)){CountAllocation();return p;}return nullptr;}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept{if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept{if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,const std::nothrow_t&) noexcept{if(p)++releases;std::free(p);}
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);
 for(std::int64_t n=0;n<1024;++n){volatile std::int64_t seed=n;const auto before=allocations,freed=releases;peak=allocations-releases;
 for(auto v:%s(seed)){hash=(hash^static_cast<std::uint64_t>(v))*UINT64_C(1099511628211);}
 if(check_counts&&(allocations-before>1||allocations-before!=releases-freed||peak>(before-freed)+1)){return 1;}}
 if(hash!=UINT64_C(%d)){return 2;}std::puts("ok");}
`, symbol, want)
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan"})
	probe = strings.Replace(probe, "check_counts=true", "check_counts=false", 1)
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), probe...)), "", "ok\n", []string{"valgrind"})
	t.Logf("1,024 evaluations × 384 inferred generic callback invocations = 393,216 invocations; 4,096 values; Go checksum %d; at most one payload allocation/evaluation, one simultaneously live payload and balanced releases; elision allowed", want)
}

const borrowedInferenceScalar = `class GenericMeter{
 owner:Box<int64>;steps:int64=0;
 Mark():void{this.steps++;boxWrite(this.owner,boxRead(this.owner)+1);}
 Increment<T extends integer>(v:T):T{this.Mark();return v+T(1);}
 Sum<T extends integer>(a:T,v:T):T{this.Mark();return a+v;}
}
function Exercise(seed:int64):[4]int64{
 let meter=new GenericMeter(box(0));let n=seed;
 for(let i=0;i<64;i++){const values:[3]int64=[n,i,seed];const mapped=values.map(meter.Increment);n=mapped.reduce(meter.Sum,0);}
 return [n,boxRead(meter.owner),meter.steps,seed];
}function result():int64{return 0;}`

func borrowedInferenceExercise(seed int64) []int64 {
	steps, box := int64(0), int64(0)
	mark := func() { steps++; box++ }
	increment := func(v int64) int64 { mark(); return v + 1 }
	sum := func(a, v int64) int64 { mark(); return a + v }
	n := seed
	for i := int64(0); i < 64; i++ {
		values := [3]int64{n, i, seed}
		var mapped [3]int64
		for j, v := range values {
			mapped[j] = increment(v)
		}
		n = 0
		for _, v := range mapped {
			n = sum(n, v)
		}
	}
	return []int64{n, box, steps, seed}
}
