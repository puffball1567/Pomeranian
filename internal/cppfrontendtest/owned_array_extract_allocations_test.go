package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

const ownedArrayExtractionAllocationSource = `
function Make(n:int64):Array<Box<int64>>{return [box(n),box(n+1),box(n+2)];}
function Refill(xs:Array<Box<int64>>,n:int64):Array<Box<int64>>{return append(xs,box(n),box(n+1),box(n+2));}
function Drain(xs:Array<Box<int64>>):int64{
 const a=arrayBoxPop(xs);const b=arrayBoxShift(xs);const c=arrayBoxRemove(xs,0);
 const p=arrayBoxPop(xs);const q=arrayBoxShift(xs);const r=arrayBoxRemove(xs,-1);
 return a.ok&&b.ok&&c.ok&&!p.ok&&!q.ok&&!r.ok&&len(xs)==0?a.value+b.value+c.value:0;
}
function result():int64{return 0;}`

func TestCPPFrontendOwnedArrayExtractionAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedArrayExtractionAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, f := range m.Functions {
		names[f.Name] = f.Symbol
	}
	h := fmt.Sprintf(`
#include <cstdlib>
#include <cstdio>
static std::size_t allocations=0,releases=0;
[[gnu::noinline]] void* operator new(std::size_t n){if(void* p=std::malloc(n?n:1)){++allocations;return p;}throw std::bad_alloc();}
[[gnu::noinline]] void* operator new(std::size_t n,const std::nothrow_t&) noexcept {if(void* p=std::malloc(n?n:1)){++allocations;return p;}return nullptr;}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,const std::nothrow_t&) noexcept {if(p)++releases;std::free(p);}
int main(){for(std::int64_t n=0;n<128;++n){const auto initial=allocations,freed=releases;{
 auto xs=%s(n);const auto before=allocations,beforeFree=releases;
 if(before-initial!=4)return 1;
 if(%s(xs)!=3*n+3)return 2;
 if(allocations!=before||releases!=beforeFree+3)return 3;
 auto refilled=%s(std::move(xs),n);
 if(allocations!=before+3||releases!=beforeFree+3)return 4;
 if(%s(refilled)!=3*n+3)return 5;
 if(allocations!=before+3||releases!=beforeFree+6)return 6;
 }if(allocations-initial!=releases-freed)return 7;}
 std::puts("ok");}
`, names["Make"], names["Drain"], names["Refill"], names["Drain"])
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 lifecycles × two drains: zero extraction allocations, exactly one owner release per successful extraction, no release on failed extraction, vector capacity reused after emptying; balanced lifecycles")
}
