package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedArraySortAllocationSource = `
function Make(n:int64):Array<Box<int64>>{return [box(n+4),box(n+1),box(n+3),box(n),box(n+2)];}
function Empty():Array<Box<int64>>{return [];}
function One(n:int64):Array<Box<int64>>{return [box(n)];}
function Compare(a:int64,b:int64):int64{return a<b?-1:(a>b?1:0);}
function Identity(v:int64,i:int64):int64{return v;}
function Sort(xs:Array<Box<int64>>):int64{return arrayBoxSort(xs,Compare);}
function Key(xs:Array<Box<int64>>):int64{return arrayBoxSortBy(xs,Identity);}
function Via(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>int64):int64{return arrayBoxSortBy(xs,cb??Identity);}
function BoolKey(xs:Array<Box<int64>>):int64{return arrayBoxSortBy(xs,(v:int64,i:int64):boolean=>i%2!=0);}
function Reserve(xs:Array<Box<int64>>):boolean{return arrayBoxReserve(xs,16);}
function Capacity(xs:Array<Box<int64>>):int64{return arrayBoxCapacity(xs);}
function Read(xs:Array<Box<int64>>,i:int64):int64{return arrayBoxRead(xs,i).value;}
function result():int64{return 0;}`

func TestCPPFrontendOwnedArraySortAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedArraySortAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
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
static std::int64_t visits=0,trace=0;
static std::int64_t Track(std::int64_t v,std::int64_t i) noexcept {++visits;trace=trace*10+i;return v;}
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
 auto xs=${Make}(n);if(!${Reserve}(xs))return 1;const auto cap=${Capacity}(xs);
 const auto a=allocations,f=releases;
 if(${Sort}(xs)!=5||allocations!=a+2||releases!=f+2||${Capacity}(xs)!=cap)return 2;
 if(${Read}(xs,0)!=n||${Read}(xs,4)!=n+4)return 3;
 const auto b=allocations,g=releases;visits=0;trace=0;
 if(${Via}(xs,Track)!=5||visits!=5||trace!=1234||allocations!=b+3||releases!=g+3||${Capacity}(xs)!=cap)return 4;
 const auto c=allocations,h=releases;
 if(${BoolKey}(xs)!=5||allocations!=c+3||releases!=h+3||${Capacity}(xs)!=cap)return 5;
 if(${Read}(xs,0)!=n||${Read}(xs,1)!=n+2||${Read}(xs,2)!=n+4||${Read}(xs,3)!=n+1||${Read}(xs,4)!=n+3)return 6;
 auto empty=${Empty}();const auto d=allocations,j=releases;visits=0;trace=0;
 if(${Sort}(empty)!=0||${Via}(empty,Track)!=0||visits!=0||allocations!=d||releases!=j)return 7;
 auto one=${One}(n);const auto e=allocations,k=releases;visits=0;trace=0;
 if(${Sort}(one)!=1||${Via}(one,Track)!=1||visits!=1||trace!=0||allocations!=e||releases!=k)return 8;
 }if(allocations-start!=releases-freed)return 9;
 }std::puts("ok");}
`)
	if strings.Contains(h, "${") {
		t.Fatal("unresolved symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 lifecycles: comparator uses two balanced index buffers, key sort uses three balanced buffers, zero owner/buffer changes; empty/singleton integer cases allocate nothing; key called once per original element in order")
}
