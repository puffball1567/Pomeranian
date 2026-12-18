package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"sort"
	"strings"
	"testing"
)

func TestCPPFrontendBorrowedSortAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": borrowedSortScalar}, "main.kirsrc", sourcecompiler.Options{})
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
		for _, v := range borrowedSortExercise(n) {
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
	t.Logf("1,024 evaluations of 32 fixed comparator/key sort pairs; 4,096 values; Go checksum %d; at most one payload allocation/evaluation, one simultaneously live payload and balanced releases; elision allowed", want)
}

const borrowedSortScalar = `class SortMeter{
 owner:Box<uint64>;calls:uint64=0;
 Observe(a:int64,b:int64):uint64{const old=boxRead(this.owner);this.calls++;boxWrite(this.owner,old*uint64(1099511628211)+uint64(a+1)*uint64(17)+uint64(b+1));return old;}
 Compare(a:int64,b:int64):int64{const old=this.Observe(a,b);return old%uint64(3)==0?0:(old%uint64(2)==0?-1:1);}
 Key(v:int64,i:int64):int64{const old=this.Observe(v,i);return (v+i+int64(old%uint64(7)))%5;}
}
function Exercise(seed:int64):[4]uint64{
 let meter=new SortMeter(box(uint64(seed)));let hash=uint64(1469598103934665603);
 for(let i=0;i<32;i++){
  const xs:[5]int64=[seed%13,i,4,-1,seed%13];const sorted=xs.toSorted(meter.Compare);const keyed=xs.toSortedBy(meter.Key);
  for(const v of sorted){hash=(hash^uint64(v))*uint64(1099511628211);}for(const v of keyed){hash=(hash^uint64(v))*uint64(1099511628211);}
 }
 return [hash,meter.calls,boxRead(meter.owner),uint64(seed)];
}function result():int64{return 0;}`

func borrowedSortExercise(seed int64) []uint64 {
	state := goBorrowedSortState{trace: uint64(seed)}
	hash := uint64(1469598103934665603)
	for i := int64(0); i < 32; i++ {
		xs := []int64{seed % 13, i, 4, -1, seed % 13}
		sorted := borrowedMerge(xs, func(a, b int64) int64 {
			old := state.observe(a, b)
			if old%3 == 0 {
				return 0
			}
			if old%2 == 0 {
				return -1
			}
			return 1
		})
		keys := make([]int64, len(xs))
		indices := make([]int, len(xs))
		for j, v := range xs {
			old := state.observe(v, int64(j))
			keys[j] = (v + int64(j) + int64(old%7)) % 5
			indices[j] = j
		}
		sort.SliceStable(indices, func(i, j int) bool { return keys[indices[i]] < keys[indices[j]] })
		for _, v := range sorted {
			hash = (hash ^ uint64(v)) * 1099511628211
		}
		for _, j := range indices {
			hash = (hash ^ uint64(xs[j])) * 1099511628211
		}
	}
	return []uint64{hash, state.calls, state.trace, uint64(seed)}
}
