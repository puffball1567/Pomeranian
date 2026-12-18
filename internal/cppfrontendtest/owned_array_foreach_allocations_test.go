package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedForEachAllocationSource = `
function Make(n:int64):Array<Box<int64>>{return [box(n),box(n+1),box(n+2),box(n+3),box(n+4)];}
function Empty():Array<Box<int64>>{return [];}
function One(n:int64):Array<Box<int64>>{return [box(n)];}
function Noop(v:int64,i:int64):void{}
function Walk(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>void):void{forEach(xs,cb??Noop);}
function Explicit(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>void):void{arrayBoxForEach(xs,cb??Noop);}
function Captured(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>void,bias:int64):void{const saved=cb??Noop;const extra=bias;forEach(xs,(v:int64,i:int64):void=>saved(v+extra,i));}
function Reserve(xs:Array<Box<int64>>):boolean{return arrayBoxReserve(xs,16);}
function Capacity(xs:Array<Box<int64>>):int64{return arrayBoxCapacity(xs);}
function Read(xs:Array<Box<int64>>,i:int64):int64{return arrayBoxRead(xs,i).value;}
function result():int64{return 0;}`

func TestCPPFrontendOwnedAlgorithmsAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedForEachAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var replacements []string
	for _, f := range m.Functions {
		replacements = append(replacements, "${"+f.Name+"}", f.Symbol)
	}
	h := strings.NewReplacer(replacements...).Replace(`
#include <cstdlib>
#include <cstdio>
static std::size_t allocations=0,releases=0;
static std::int64_t visits=0,base=0;static std::uint64_t trace=0;static bool bad=false;
static void Track(std::int64_t v,std::int64_t i) noexcept {++visits;trace=trace*10+static_cast<std::uint64_t>(i+1);if(v!=base+i)bad=true;}
static void TrackBias(std::int64_t v,std::int64_t i) noexcept {Track(v-7,i);}
[[gnu::noinline]] void* operator new(std::size_t n){if(void* p=std::malloc(n?n:1)){++allocations;return p;}throw std::bad_alloc();}
[[gnu::noinline]] void* operator new(std::size_t n,const std::nothrow_t&) noexcept {if(void* p=std::malloc(n?n:1)){++allocations;return p;}return nullptr;}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,const std::nothrow_t&) noexcept {if(p)++releases;std::free(p);}
int main(){for(std::int64_t n=0;n<128;++n){
 const auto start=allocations,freed=releases;{
 auto xs=${Make}(n);if(!${Reserve}(xs))return 1;const auto cap=${Capacity}(xs);base=n;
 const auto a=allocations,f=releases;
 visits=0;trace=0;${Walk}(xs,Track);if(visits!=5||trace!=12345)return 2;
 visits=0;trace=0;${Explicit}(xs,Track);if(visits!=5||trace!=12345)return 3;
 visits=0;trace=0;${Captured}(xs,TrackBias,7);if(visits!=5||trace!=12345)return 4;
 if(allocations!=a||releases!=f||bad||${Capacity}(xs)!=cap)return 5;
 for(std::int64_t i=0;i<5;++i)if(${Read}(xs,i)!=n+i)return 6;
 const auto empty=${Empty}();const auto b=allocations,g=releases;visits=0;trace=0;
 ${Walk}(empty,Track);${Explicit}(empty,Track);${Captured}(empty,TrackBias,7);
 if(visits!=0||allocations!=b||releases!=g)return 7;
 const auto one=${One}(n);const auto c=allocations,j=releases;visits=0;trace=0;
 ${Walk}(one,Track);${Explicit}(one,Track);${Captured}(one,TrackBias,7);
 if(visits!=3||trace!=111||allocations!=c||releases!=j||bad)return 8;
 }if(allocations-start!=releases-freed)return 9;
 }std::puts("ok");}
`)
	if strings.Contains(h, "${") {
		t.Fatal("unresolved symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 lifecycles: alias/explicit visitors and captured callable/scalar environments add zero allocations/releases; exact visits/order; empty/singleton behavior, original payloads/capacity and balanced cleanup")
}
