package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedArrayQueryAllocationSource = `
function Make(n:int64):Array<Box<int64>>{return [box(n),box(n+1),box(n+2),box(n+3),box(n+4)];}
function Empty():Array<Box<int64>>{return [];}
function One(n:int64):Array<Box<int64>>{return [box(n)];}
function Fallback(v:int64,i:int64):boolean{return false;}
function First(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>boolean):int64{return arrayBoxFindIndex(xs,cb??Fallback);}
function Last(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>boolean):int64{return arrayBoxFindLastIndex(xs,cb??Fallback);}
function Some(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>boolean):boolean{return arrayBoxSome(xs,cb??Fallback);}
function Every(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>boolean):boolean{return arrayBoxEvery(xs,cb??Fallback);}
function Reserve(xs:Array<Box<int64>>):boolean{return arrayBoxReserve(xs,16);}
function Capacity(xs:Array<Box<int64>>):int64{return arrayBoxCapacity(xs);}
function Read(xs:Array<Box<int64>>,i:int64):int64{return arrayBoxRead(xs,i).value;}
function result():int64{return 0;}`

func TestCPPFrontendOwnedArrayQueryAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedArrayQueryAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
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
static std::int64_t visits=0,trace=0,wanted=-1,base=0;
static bool invert=false,bad=false;
static bool Track(std::int64_t v,std::int64_t i) noexcept {++visits;trace=trace*10+i+1;if(v!=base+i)bad=true;return invert?i!=wanted:i==wanted;}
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
 auto items=${Make}(n);if(!${Reserve}(items))return 1;const auto cap=${Capacity}(items);const auto& xs=items;base=n;
 const auto a=allocations,f=releases;
 for(wanted=-1;wanted<=5;++wanted){
  const bool found=wanted>=0&&wanted<5;
  const auto count=found?wanted+1:5;const auto reverse_count=found?5-wanted:5;
  std::int64_t forward_trace=0,reverse_trace=0;
  for(std::int64_t i=0;i<count;++i)forward_trace=forward_trace*10+i+1;
  for(std::int64_t i=0;i<reverse_count;++i)reverse_trace=reverse_trace*10+5-i;
  visits=0;trace=0;invert=false;
  if(${First}(xs,Track)!=(found?wanted:-1)||visits!=count||trace!=forward_trace)return 2;
  visits=0;trace=0;
  if(${Last}(xs,Track)!=(found?wanted:-1)||visits!=reverse_count||trace!=reverse_trace)return 3;
  visits=0;trace=0;
  if(${Some}(xs,Track)!=found||visits!=count||trace!=forward_trace)return 4;
  visits=0;trace=0;invert=true;
  if(${Every}(xs,Track)==found||visits!=count||trace!=forward_trace)return 5;
 }
 if(bad||allocations!=a||releases!=f||${Capacity}(xs)!=cap)return 6;
 for(std::int64_t i=0;i<5;++i)if(${Read}(xs,i)!=n+i)return 7;
 const auto empty=${Empty}();const auto b=allocations,g=releases;visits=0;trace=0;
 if(${First}(empty,Track)!=-1||${Last}(empty,Track)!=-1||${Some}(empty,Track)||!${Every}(empty,Track)||visits!=0||allocations!=b||releases!=g)return 8;
 const auto one=${One}(n);const auto c=allocations,j=releases;wanted=0;invert=false;visits=0;trace=0;
 if(${First}(one,Track)!=0||${Last}(one,Track)!=0||!${Some}(one,Track)||!${Every}(one,Track)||visits!=4||trace!=1111||allocations!=c||releases!=j||bad)return 9;
 }if(allocations-start!=releases-freed)return 10;
 }std::puts("ok");}
`)
	if strings.Contains(h, "${") {
		t.Fatal("unresolved symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 lifecycles: zero query allocations/releases; exact short-circuit forward/reverse callback counts and original-index traces; empty/singleton results; payload/capacity stability and balanced destruction")
}
