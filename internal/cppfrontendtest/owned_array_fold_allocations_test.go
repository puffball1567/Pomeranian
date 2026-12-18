package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedArrayFoldAllocationSource = `
function Make(n:int64):Array<Box<int64>>{return [box(n),box(n+1),box(n+2),box(n+3),box(n+4)];}
function Empty():Array<Box<int64>>{return [];}
function One(n:int64):Array<Box<int64>>{return [box(n)];}
function Step(a:uint64,v:int64,i:int64):uint64{return a;}
function Left(xs:Array<Box<int64>>,cb:(a:uint64,v:int64,i:int64)=>uint64,seed:uint64):uint64{return arrayBoxReduce(xs,cb??Step,seed);}
function Right(xs:Array<Box<int64>>,cb:(a:uint64,v:int64,i:int64)=>uint64,seed:uint64):uint64{return arrayBoxReduceRight(xs,cb??Step,seed);}
function Captured(xs:Array<Box<int64>>,bias:int64,seed:uint64):uint64{const extra=bias;return arrayBoxReduce(xs,(a:uint64,v:int64,i:int64):uint64=>a*uint64(131)+uint64(v+extra)+uint64(i),seed);}
function Reserve(xs:Array<Box<int64>>):boolean{return arrayBoxReserve(xs,16);}
function Capacity(xs:Array<Box<int64>>):int64{return arrayBoxCapacity(xs);}
function Read(xs:Array<Box<int64>>,i:int64):int64{return arrayBoxRead(xs,i).value;}
function result():int64{return 0;}`

func TestCPPFrontendOwnedArrayFoldAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedArrayFoldAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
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
static std::uint64_t trace=0;
static std::int64_t visits=0,base=0;
static bool bad=false;
static std::uint64_t Track(std::uint64_t a,std::int64_t v,std::int64_t i) noexcept {++visits;trace=trace*131+static_cast<std::uint64_t>(i+1);if(v!=base+i)bad=true;return a*131+static_cast<std::uint64_t>(i+1);}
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
 const auto a=allocations,f=releases;const auto seed=std::numeric_limits<std::uint64_t>::max()-static_cast<std::uint64_t>(n);
 std::uint64_t left=seed,right=seed,left_trace=0,right_trace=0,captured=seed;
 for(std::uint64_t i=0;i<5;++i){left=left*131+i+1;right=right*131+5-i;left_trace=left_trace*131+i+1;right_trace=right_trace*131+5-i;captured=captured*131+static_cast<std::uint64_t>(n+7)+2*i;}
 visits=0;trace=0;if(${Left}(xs,Track,seed)!=left||visits!=5||trace!=left_trace)return 2;
 visits=0;trace=0;if(${Right}(xs,Track,seed)!=right||visits!=5||trace!=right_trace)return 3;
 if(${Captured}(xs,7,seed)!=captured||allocations!=a||releases!=f||bad||${Capacity}(xs)!=cap)return 4;
 for(std::int64_t i=0;i<5;++i)if(${Read}(xs,i)!=n+i)return 5;
 const auto empty=${Empty}();const auto b=allocations,g=releases;visits=0;trace=0;
 if(${Left}(empty,Track,seed)!=seed||${Right}(empty,Track,seed)!=seed||visits!=0||allocations!=b||releases!=g)return 6;
 const auto one=${One}(n);const auto c=allocations,j=releases;visits=0;trace=0;
 if(${Left}(one,Track,seed)!=seed*131+1||${Right}(one,Track,seed)!=seed*131+1||visits!=2||trace!=132||bad||allocations!=c||releases!=j)return 7;
 }if(allocations-start!=releases-freed)return 8;
 }std::puts("ok");}
`)
	if strings.Contains(h, "${") {
		t.Fatal("unresolved symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 lifecycles: zero scalar fold allocations/releases, exact forward/reverse visit counts and original indices, copied scalar captures, unsigned wrapping, empty/singleton seeds and balanced cleanup")
}
