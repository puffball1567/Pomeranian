package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func testTemporaryFieldAllocation(t *testing.T) {
	source := `type R={owner:Box<int64>,other:Box<int64>,tag:int64};function Fresh(n:int64):R{return {owner:box(n),other:box(n+1),tag:n+2};}function View(p:Box<int64>,n:int64):int64{return boxRead(p)+n;}function Mut(p:Box<int64>,n:int64):int64{boxWrite(p,boxRead(p)+n);return boxRead(p);}function Clone(p:Box<int64>,n:int64):Box<int64>{return box(boxRead(p)+n);}function Exercise(n:int64):int64{let sum=0;for(let i=0;i<64;i++){sum+=View(Fresh(n+i).owner,3);sum+=Mut(Fresh(n+i).other,5);sum+=boxRead(Clone(Fresh(n+i).owner,7));}return sum;}function result():int64{return 0;}`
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
struct NativeRecord{kir_owned_scalar<std::int64_t> owner,other;std::int64_t tag;};
static NativeRecord NativeFresh(std::int64_t n){return {kir_owned_scalar<std::int64_t>(n),kir_owned_scalar<std::int64_t>(n+1),n+2};}
static std::int64_t Native(std::int64_t n){std::int64_t sum=0;for(std::int64_t i=0;i<64;++i){
 {auto record=NativeFresh(n+i);const auto& field=record.owner;sum+=field.read()+3;}
 {auto record=NativeFresh(n+i);auto& field=record.other;field.write(field.read()+5);sum+=field.read();}
 {auto record=NativeFresh(n+i);const auto& field=record.owner;kir_owned_scalar<std::int64_t> copied(field.read()+7);sum+=copied.read();}
 }return sum;}
int main(){for(std::int64_t n=0;n<128;++n){const auto a=allocations,d=releases;const auto got=%s(n);const auto used=allocations-a,freed=releases-d;if(used!=freed){return 1;}const auto b=allocations,e=releases;const auto expected=Native(n);if(got!=expected||allocations-b!=used||releases-e!=freed){return 2;}}std::puts("ok");}
`, symbol)
	checkMapNativeModes(t, append(cpp, []byte(h)...), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 cycles × 64 iterations: readonly/mutable temporary record fields and owning-return factories match handwritten C++ ordered locals in values and observed allocation/release deltas")
}
