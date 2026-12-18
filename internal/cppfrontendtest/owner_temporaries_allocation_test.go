package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func testOwnerTemporaryAllocation(t *testing.T) {
	source := `type R={owner:Box<int64>,tag:int64};function View(p:Box<int64>,n:int64):int64{return boxRead(p)+n;}function Mut(p:Box<int64>,n:int64):int64{boxWrite(p,boxRead(p)+n);return boxRead(p);}function Take(r:R,n:int64):int64{const q=r;return boxRead(q.owner)+q.tag+n;}function Probe(p:BoundedBox<int64>,n:int64):int64{const extra=boxHas(tryBox(0));return boxReadChecked(p).value+n+(extra?1000:0);}function Exercise(n:int64):int64{let sum=0;for(let i=0;i<64;i++){sum+=View(box(n+i),View(box(1),2));sum+=Mut(box(n+i),boxRead(box(2)));sum+=Take({owner:box(n+i),tag:3},4);sum+=Probe(tryBox(n+i),boxReadChecked(tryBox(2)).value);}return sum;}function result():int64{return 0;}`
	capacity := uint32(1)
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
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
struct PoolSnapshot{bool ok;std::int64_t value;};
static std::int64_t Native(std::int64_t n){std::int64_t sum=0;for(std::int64_t i=0;i<64;++i){
 {kir_owned_scalar<std::int64_t> outer(n+i);std::int64_t delta;{kir_owned_scalar<std::int64_t> inner(1);delta=inner.read()+2;}sum+=outer.read()+delta;}
 {kir_owned_scalar<std::int64_t> outer(n+i);std::int64_t delta;{kir_owned_scalar<std::int64_t> inner(2);delta=inner.read();}outer.write(outer.read()+delta);sum+=outer.read();}
 {struct R{kir_owned_scalar<std::int64_t> owner;std::int64_t tag;};R temporary{kir_owned_scalar<std::int64_t>(n+i),3};auto moved=std::move(temporary);sum+=moved.owner.read()+moved.tag+4;}
 {kir_bounded_box<std::int64_t> outer(n+i);std::int64_t delta;{kir_bounded_box<std::int64_t> inner(2);delta=inner.template read<PoolSnapshot>().value;}const bool extra=kir_bounded_box<std::int64_t>(0).has();sum+=outer.template read<PoolSnapshot>().value+delta+(extra?1000:0);}
 }return sum;}
int main(){for(std::int64_t n=0;n<128;++n){const auto a=allocations,d=releases;const auto got=%s(n);const auto used=allocations-a,freed=releases-d;if(used!=freed){return 1;}const auto b=allocations,e=releases;const auto expected=Native(n);if(got!=expected||allocations-b!=used||releases-e!=freed){return 2;}for(const auto& slot:kir_box_slots){if(slot.occupied.load()){return 3;}}}std::puts("ok");}
`, symbol)
	checkMapNativeModes(t, append(cpp, []byte(h)...), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 cycles × 64 iterations: direct/nested Box, mutable temporary, consumed record and bounded temporary arguments match handwritten C++ ordered locals in values and observed allocation/release deltas; zero occupied slots")
}
