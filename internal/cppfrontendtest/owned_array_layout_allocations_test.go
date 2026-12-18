package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

const ownedArrayLayoutAllocationSource = `
function Make(n:int64):Array<Box<int64>>{return [box(n),box(n+1),box(n+2),box(n+3),box(n+4)];}
function Refill(xs:Array<Box<int64>>,n:int64):Array<Box<int64>>{return append(xs,box(n),box(n+1),box(n+2),box(n+3),box(n+4));}
function Swap(xs:Array<Box<int64>>,a:int64,b:int64):boolean{return arrayBoxSwap(xs,a,b);}
function Move(xs:Array<Box<int64>>,a:int64,b:int64):boolean{return arrayBoxMove(xs,a,b);}
function Cut(xs:Array<Box<int64>>,n:int64):boolean{return arrayBoxTruncate(xs,n);}
function Clear(xs:Array<Box<int64>>):int64{return arrayBoxClear(xs);}
function Read(xs:Array<Box<int64>>,i:int64):int64{return arrayBoxRead(xs,i).value;}
function result():int64{return 0;}`

func TestCPPFrontendOwnedArrayLayoutAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedArrayLayoutAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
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
 if(before-initial!=6)return 1;
 if(!%s(xs,0,4)||allocations!=before||releases!=beforeFree)return 2;
 if(!%s(xs,4,1)||allocations!=before||releases!=beforeFree)return 3;
 if(%s(xs,0)!=n+4||%s(xs,1)!=n||%s(xs,4)!=n+3)return 4;
 if(!%s(xs,2,2)||allocations!=before||releases!=beforeFree)return 5;
 if(!%s(xs,1,1)||allocations!=before||releases!=beforeFree)return 6;
 if(%s(xs,-1,0)||%s(xs,0,99)||%s(xs,-1)||%s(xs,99))return 7;
 if(allocations!=before||releases!=beforeFree)return 8;
 if(!%s(xs,3)||allocations!=before||releases!=beforeFree+2)return 9;
 if(!%s(xs,3)||allocations!=before||releases!=beforeFree+2)return 10;
 if(%s(xs)!=3||allocations!=before||releases!=beforeFree+5)return 11;
 if(%s(xs)!=0||!%s(xs,0)||%s(xs,1)||%s(xs,0,0)||%s(xs,0,0))return 12;
 if(allocations!=before||releases!=beforeFree+5)return 13;
 auto refilled=%s(std::move(xs),n);
 if(allocations!=before+5||releases!=beforeFree+5)return 14;
 if(%s(refilled)!=5||allocations!=before+5||releases!=beforeFree+10)return 15;
 }if(allocations-initial!=releases-freed)return 16;}
 std::puts("ok");}
`, names["Make"], names["Swap"], names["Move"], names["Read"], names["Read"], names["Read"], names["Swap"], names["Move"], names["Swap"], names["Move"], names["Cut"], names["Cut"], names["Cut"], names["Cut"], names["Clear"], names["Clear"], names["Cut"], names["Cut"], names["Swap"], names["Move"], names["Refill"], names["Clear"])
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 lifecycles: per-operation counts show zero allocations/releases for swap/move and failures; truncate frees exactly the suffix; clear frees exactly the survivors; refill reuses capacity; complete lifecycles balance")
}
