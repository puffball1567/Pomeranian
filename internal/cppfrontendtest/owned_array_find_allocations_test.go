package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedArrayFindAllocationSource = `
function Make(n:int64):Array<Box<int64>>{return [box(n),box(n+1),box(n+2),box(n+3),box(n+4)];}
function Empty():Array<Box<int64>>{return [];}
function One(n:int64):Array<Box<int64>>{return [box(n)];}
function No(v:int64,i:int64):boolean{return false;}
function First(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>boolean):{ok:boolean;value:int64}{return find(xs,cb??No);}
function Last(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>boolean):{ok:boolean;value:int64}{return arrayBoxFindLast(xs,cb??No);}
function Or(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>boolean,fallback:int64):int64{return findOr(xs,cb??No,fallback);}
function LastOr(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>boolean,fallback:int64):int64{return arrayBoxFindLastOr(xs,cb??No,fallback);}
function Captured(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>boolean,bias:int64,fallback:int64):int64{const saved=cb??No;const extra=bias;return findLastOr(xs,(v:int64,i:int64):boolean=>saved(v+extra,i),fallback);}
function Reserve(xs:Array<Box<int64>>):boolean{return arrayBoxReserve(xs,16);}
function Capacity(xs:Array<Box<int64>>):int64{return arrayBoxCapacity(xs);}
function Read(xs:Array<Box<int64>>,i:int64):int64{return arrayBoxRead(xs,i).value;}
function result():int64{return 0;}`

func TestCPPFrontendOwnedArrayFindAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedArrayFindAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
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
static std::int64_t visits=0,base=0;static std::uint64_t trace=0;static bool bad=false;static int mode=0;
static bool Track(std::int64_t v,std::int64_t i) noexcept {++visits;trace=trace*10+static_cast<std::uint64_t>(i+1);if(v!=base+i)bad=true;return mode==2||(mode==1&&i==2);}
static bool TrackBias(std::int64_t v,std::int64_t i) noexcept {return Track(v-7,i);}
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
 for(mode=0;mode<3;++mode){
 const auto left=mode==0?0:mode==1?n+2:n;const auto right=mode==0?0:mode==1?n+2:n+4;
 const std::int64_t count=mode==0?5:mode==1?3:1;
 const std::uint64_t forward=mode==0?12345:mode==1?123:1,reverse=mode==0?54321:mode==1?543:5;
 visits=0;trace=0;const auto first=${First}(xs,Track);if(first.F0!=(mode!=0)||first.F1!=left||visits!=count||trace!=forward)return 2;
 visits=0;trace=0;const auto last=${Last}(xs,Track);if(last.F0!=(mode!=0)||last.F1!=right||visits!=count||trace!=reverse)return 3;
 visits=0;trace=0;if(${Or}(xs,Track,-7)!=(mode==0?-7:left)||visits!=count||trace!=forward)return 4;
 visits=0;trace=0;if(${LastOr}(xs,Track,-7)!=(mode==0?-7:right)||visits!=count||trace!=reverse)return 5;
 visits=0;trace=0;if(${Captured}(xs,TrackBias,7,-7)!=(mode==0?-7:right)||visits!=count||trace!=reverse)return 6;
 }
 if(allocations!=a||releases!=f||bad||${Capacity}(xs)!=cap)return 7;
 for(std::int64_t i=0;i<5;++i)if(${Read}(xs,i)!=n+i)return 8;
 const auto empty=${Empty}();const auto b=allocations,g=releases;visits=0;trace=0;
 if(${First}(empty,Track).F0||${Last}(empty,Track).F0||${Or}(empty,Track,-7)!=-7||${LastOr}(empty,Track,-7)!=-7||${Captured}(empty,TrackBias,7,-7)!=-7||visits!=0||allocations!=b||releases!=g)return 9;
 const auto one=${One}(n);const auto c=allocations,j=releases;mode=2;visits=0;trace=0;
 if(${Or}(one,Track,-7)!=n||${LastOr}(one,Track,-7)!=n||visits!=2||trace!=11||allocations!=c||releases!=j||bad)return 10;
 }if(allocations-start!=releases-freed)return 11;
 }std::puts("ok");}
`)
	if strings.Contains(h, "${") {
		t.Fatal("unresolved symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 lifecycles: zero integer search allocations/releases, forward/reverse short-circuit counts/traces, non-null callback fallbacks, captured callable/scalar environments, empty/singleton results, unchanged payloads/capacity and balanced cleanup")
}
