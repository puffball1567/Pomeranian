package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func testFieldExtractionAllocation(t *testing.T) {
	source := `type R={owner:Box<int64>,extra:Box<int64>,tag:int64};function Fresh(n:int64):R{return {owner:box(n),extra:box(n+1),tag:n+2};}function Pick(n:int64):Box<int64>{return Fresh(n).owner;}function Take(p:Box<int64>):int64{const q=p;return boxRead(q);}function Exercise(n:int64):int64{let sum=0;for(let i=0;i<64;i++){sum+=Take(Fresh(n+i).owner);const p=Fresh(n+i).extra;sum+=boxRead(p);const q=Pick(n+i);sum+=boxRead(q);const r:R={owner:Fresh(n+i).extra,extra:box(0),tag:0};sum+=boxRead(r.owner);}return sum;}function result():int64{return 0;}`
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
		t.Fatal("exercise missing")
	}
	h := fmt.Sprintf(`
#include <cstdlib>
#include <cstdio>
static std::size_t allocations=0,releases=0;
[[gnu::noinline]] void* operator new(std::size_t size){if(void* p=std::malloc(size?size:1)){++allocations;return p;}throw std::bad_alloc();}
[[gnu::noinline]] void* operator new(std::size_t size,const std::nothrow_t&) noexcept {if(void* p=std::malloc(size?size:1)){++allocations;return p;}return nullptr;}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,const std::nothrow_t&) noexcept {if(p)++releases;std::free(p);}
struct NativeRecord{kir_owned_scalar<std::int64_t> owner,extra;std::int64_t tag;};
static NativeRecord NativeFresh(std::int64_t n){return {kir_owned_scalar<std::int64_t>(n),kir_owned_scalar<std::int64_t>(n+1),n+2};}
static kir_owned_scalar<std::int64_t> NativePick(std::int64_t n){auto r=NativeFresh(n);return std::move(r.owner);}
static kir_owned_scalar<std::int64_t> NativeExtra(std::int64_t n){auto r=NativeFresh(n);return std::move(r.extra);}
static std::int64_t NativeTake(kir_owned_scalar<std::int64_t> p){auto q=std::move(p);return q.read();}
static std::int64_t Native(std::int64_t n){std::int64_t sum=0;for(std::int64_t i=0;i<64;++i){
 {auto record=NativeFresh(n+i);sum+=NativeTake(std::move(record.owner));}
 auto p=NativeExtra(n+i);sum+=p.read();auto q=NativePick(n+i);sum+=q.read();
 NativeRecord r{NativeExtra(n+i),kir_owned_scalar<std::int64_t>(0),0};sum+=r.owner.read();
 }return sum;}
int main(){for(std::int64_t n=0;n<128;++n){const auto a=allocations,d=releases;const auto got=%s(n);const auto used=allocations-a,freed=releases-d;if(used!=freed){return 1;}const auto b=allocations,e=releases;const auto expected=Native(n);if(got!=expected||allocations-b!=used||releases-e!=freed){return 2;}}std::puts("ok");}
`, symbol)
	checkMapNativeModes(t, append(cpp, []byte(h)...), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 cycles × 64 iterations: consumed, stored, returned and repacked temporary field owners match handwritten C++ ordered locals in values and observed allocation/release deltas")
}
