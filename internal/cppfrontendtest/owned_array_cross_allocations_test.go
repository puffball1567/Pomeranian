package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedArrayCrossAllocationSource = `
function MakeTarget(n:int64):Array<Box<int64>>{return [box(n),box(n+1)];}
function MakeSource(n:int64):Array<Box<int64>>{return [box(n+2),box(n+3),box(n+4)];}
function MakeOne(n:int64):Array<Box<int64>>{return [box(n)];}
function Empty():Array<Box<int64>>{return [];}
function Transfer(d:Array<Box<int64>>,s:Array<Box<int64>>,i:int64):boolean{return arrayBoxTransfer(d,s,i);}
function All(d:Array<Box<int64>>,s:Array<Box<int64>>):boolean{return arrayBoxTransferAll(d,s);}
function Exchange(d:Array<Box<int64>>,s:Array<Box<int64>>,i:int64,j:int64):boolean{return arrayBoxExchange(d,s,i,j);}
function Reserve(d:Array<Box<int64>>,n:int64):boolean{return arrayBoxReserve(d,n);}
function ReserveUnsigned(d:Array<Box<int64>>,n:uint64):boolean{return arrayBoxReserve(d,n);}
function Capacity(d:Array<Box<int64>>):int64{return arrayBoxCapacity(d);}
function Read(d:Array<Box<int64>>,i:int64):int64{return arrayBoxRead(d,i).value;}
function Clear(d:Array<Box<int64>>):int64{return arrayBoxClear(d);}
function result():int64{return 0;}`

func TestCPPFrontendOwnedArrayTransferAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedArrayCrossAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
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
 {const auto start=allocations,freed=releases;{
 auto d=${MakeTarget}(n);auto s=${MakeSource}(n);
 const auto before=allocations,beforeFree=releases;
 if(before-start!=7)return 1;
 if(!${Reserve}(d,16)||allocations!=before+1||releases!=beforeFree+1)return 2;
 if(!${Reserve}(s,16)||allocations!=before+2||releases!=beforeFree+2)return 3;
 const auto ready=allocations,readyFree=releases;
 const auto dc=${Capacity}(d),sc=${Capacity}(s);
 if(dc<16||sc<16||!${Reserve}(d,0))return 4;
 if(${Reserve}(d,std::numeric_limits<std::int64_t>::min())||${ReserveUnsigned}(s,std::numeric_limits<std::uint64_t>::max()))return 5;
 if(allocations!=ready||releases!=readyFree)return 6;
 if(!${Exchange}(d,s,0,2)||allocations!=ready||releases!=readyFree)return 7;
 if(!${Transfer}(d,s,1)||allocations!=ready||releases!=readyFree)return 8;
 if(!${All}(d,s)||allocations!=ready||releases!=readyFree)return 9;
 if(${Transfer}(d,d,0)||${All}(d,d)||!${Exchange}(d,d,0,4))return 10;
 if(${Transfer}(d,s,0)||${Exchange}(d,s,0,0)||!${All}(d,s))return 11;
 if(allocations!=ready||releases!=readyFree||${Capacity}(d)!=dc||${Capacity}(s)!=sc)return 12;
 if(${Read}(d,0)!=n||${Read}(d,1)!=n+1||${Read}(d,2)!=n+3||${Read}(d,3)!=n+2||${Read}(d,4)!=n+4)return 13;
 if(${Clear}(d)!=5||allocations!=ready||releases!=readyFree+5)return 14;
 }if(allocations-start!=releases-freed)return 15;}
 {const auto start=allocations,freed=releases;{
 auto d=${Empty}();auto s=${MakeOne}(n);
 const auto before=allocations,beforeFree=releases;
 if(!${Transfer}(d,s,0)||allocations!=before+1||releases!=beforeFree)return 16;
 if(${Read}(d,0)!=n)return 17;
 }if(allocations-start!=releases-freed)return 18;}
 {const auto start=allocations,freed=releases;{
 auto d=${Empty}();auto s=${MakeSource}(n);
 const auto before=allocations,beforeFree=releases;
 if(!${All}(d,s)||allocations!=before+1||releases!=beforeFree)return 19;
 if(${Read}(d,0)!=n+2||${Read}(d,2)!=n+4)return 20;
 }if(allocations-start!=releases-freed)return 21;}
 }std::puts("ok");}
`)
	if strings.Contains(h, "${") {
		t.Fatal("unresolved harness symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 × three lifecycles: prepared transfers/exchanges allocate and release nothing; unreserved single/bulk transfer adds one vector allocation and releases no Box; reserve reallocates only buffers; all lifecycles balance")
}
