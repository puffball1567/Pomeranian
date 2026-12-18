package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedArrayInsertionAllocationSource = `
function MakeTarget(n:int64):Array<Box<int64>>{return [box(n),box(n+1)];}
function MakeSource(n:int64):Array<Box<int64>>{return [box(n+2),box(n+3),box(n+4)];}
function Empty():Array<Box<int64>>{return [];}
function NewBox(n:int64):Box<int64>{return box(n);}
function Push(d:Array<Box<int64>>,p:Box<int64>):boolean{return arrayBoxPush(d,p);}
function Insert(d:Array<Box<int64>>,i:uint64,p:Box<int64>):boolean{return arrayBoxInsert(d,i,p);}
function Range(d:Array<Box<int64>>,s:Array<Box<int64>>,a:uint64,n:uint64):boolean{return arrayBoxTransferRange(d,s,a,n);}
function Reserve(d:Array<Box<int64>>):boolean{return arrayBoxReserve(d,16);}
function Read(d:Array<Box<int64>>,i:int64):int64{return arrayBoxRead(d,i).value;}
function result():int64{return 0;}`

func TestCPPFrontendOwnedArrayInsertionAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedArrayInsertionAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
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
 if(!${Reserve}(d)||!${Reserve}(s))return 1;
 auto p=${NewBox}(n+5);const auto a=allocations,f=releases;
 if(!${Push}(d,std::move(p))||allocations!=a||releases!=f)return 2;
 auto q=${NewBox}(n+6);const auto b=allocations,g=releases;
 if(!${Insert}(d,1,std::move(q))||allocations!=b||releases!=g)return 3;
 auto invalid=${NewBox}(n+7);const auto c=allocations,h=releases;
 if(${Insert}(d,std::numeric_limits<std::uint64_t>::max(),std::move(invalid))||allocations!=c||releases!=h+1)return 4;
 const auto ready=allocations,rf=releases;
 if(!${Range}(d,s,1,2)||allocations!=ready||releases!=rf)return 5;
 if(!${Range}(d,s,1,0)||${Range}(d,s,2,0)||${Range}(d,s,0,std::numeric_limits<std::uint64_t>::max()))return 6;
 if(allocations!=ready||releases!=rf)return 7;
 if(${Read}(d,0)!=n||${Read}(d,1)!=n+6||${Read}(d,2)!=n+1||${Read}(d,3)!=n+5||${Read}(d,4)!=n+3||${Read}(d,5)!=n+4||${Read}(s,0)!=n+2)return 8;
 }if(allocations-start!=releases-freed)return 9;}
 {const auto start=allocations,freed=releases;{
 auto d=${Empty}();auto s=${MakeSource}(n);const auto a=allocations,f=releases;
 if(!${Range}(d,s,1,0)||allocations!=a||releases!=f)return 10;
 if(!${Range}(d,s,0,3)||allocations!=a+1||releases!=f)return 11;
 if(${Read}(d,0)!=n+2||${Read}(d,2)!=n+4)return 12;
 }if(allocations-start!=releases-freed)return 13;}
 {const auto start=allocations,freed=releases;{
 auto d=${Empty}();auto p=${NewBox}(n);const auto a=allocations,f=releases;
 if(!${Insert}(d,0,std::move(p))||allocations!=a+1||releases!=f||${Read}(d,0)!=n)return 14;
 }if(allocations-start!=releases-freed)return 15;}
 }std::puts("ok");}
`)
	if strings.Contains(h, "${") {
		t.Fatal("unresolved harness symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 × three lifecycles: prepared insert/push/range add zero allocations/releases; invalid insert releases exactly its incoming Box; unreserved operations grow only vector buffers; all allocations balance")
}
