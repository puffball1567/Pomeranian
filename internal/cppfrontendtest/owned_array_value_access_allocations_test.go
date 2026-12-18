package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedArrayValueAccessAllocationSource = `
function Make(n:int64):Array<Box<int64>>{return [box(n),box(n+1),box(n),box(n+3),box(n)];}
function Empty():Array<Box<int64>>{return [];}
function One(n:int64):Array<Box<int64>>{return [box(n)];}
function First(xs:Array<Box<int64>>,v:int64,start:int64):int64{return xs.indexOf(v,start);}
function Last(xs:Array<Box<int64>>,v:int64,start:int64):int64{return arrayBoxLastIndexOf(xs,v,start);}
function Has(xs:Array<Box<int64>>,v:int64,start:int64):boolean{return xs.includes(v,start);}
function At(xs:Array<Box<int64>>,i:int64):{ok:boolean;value:int64}{return xs.at(i);}
function Huge(xs:Array<Box<int64>>):{ok:boolean;value:int64}{return arrayBoxAt(xs,uint64(18446744073709551615));}
function Read(xs:Array<Box<int64>>,i:int64):{ok:boolean;value:int64}{return xs.read(i);}
function Reserve(xs:Array<Box<int64>>):boolean{return arrayBoxReserve(xs,16);}
function Capacity(xs:Array<Box<int64>>):int64{return arrayBoxCapacity(xs);}
function result():int64{return 0;}`

func TestCPPFrontendOwnedArrayValueAccessAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedArrayValueAccessAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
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
 auto xs=${Make}(n);if(!${Reserve}(xs))return 1;const auto cap=${Capacity}(xs);const auto a=allocations,f=releases;
 if(${First}(xs,n,0)!=0||${First}(xs,n,1)!=2||${First}(xs,n,-1)!=4||${Last}(xs,n,4)!=4||${Last}(xs,n,-2)!=2||!${Has}(xs,n,-1)||${Has}(xs,n+9,0))return 2;
 if(${First}(xs,n,std::numeric_limits<std::int64_t>::max())!=-1||${Last}(xs,n,std::numeric_limits<std::int64_t>::min())!=-1||${First}(xs,n,std::numeric_limits<std::int64_t>::min())!=0)return 3;
 const auto last=${At}(xs,-1),before=${At}(xs,-2),zero=${At}(xs,-5);
 if(!last.F0||last.F1!=n||!before.F0||before.F1!=n+3||!zero.F0||zero.F1!=n||${At}(xs,-6).F0||${At}(xs,std::numeric_limits<std::int64_t>::min()).F0||${Huge}(xs).F0||${Read}(xs,-1).F0)return 4;
 if(allocations!=a||releases!=f||${Capacity}(xs)!=cap)return 5;
 for(std::int64_t i=0;i<5;++i)if(${Read}(xs,i).F1!=(i==1?n+1:i==3?n+3:n))return 6;
 const auto empty=${Empty}();const auto b=allocations,g=releases;
 if(${First}(empty,n,0)!=-1||${Last}(empty,n,0)!=-1||${Has}(empty,n,0)||${At}(empty,-1).F0||${Huge}(empty).F0||allocations!=b||releases!=g)return 7;
 const auto one=${One}(n);const auto c=allocations,j=releases;
 if(${First}(one,n,0)!=0||${Last}(one,n,-1)!=0||!${Has}(one,n,-1)||${At}(one,-1).F1!=n||${At}(one,1).F0||allocations!=c||releases!=j)return 8;
 }if(allocations-start!=releases-freed)return 9;
 }std::puts("ok");}
`)
	if strings.Contains(h, "${") {
		t.Fatal("unresolved symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 lifecycles: zero integer value-search/relative-read allocations/releases, signed start extremes and uint64-max index, empty/singleton results, unchanged payloads/capacity and balanced cleanup")
}
