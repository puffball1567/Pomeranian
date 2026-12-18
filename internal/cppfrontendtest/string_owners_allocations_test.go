package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const stringOwnerAllocationSource = `
function Make():Box<string>{return box("initial-long-string-payload-0123456789012345678901234567890123456789");}
function Rewrite(p:Box<string>):void{boxWrite(p,"changed-long-string-payload-0123456789012345678901234567890123456789");}
function Read(p:Box<string>):string{return boxRead(p);}
function Empty():Array<Box<string>>{return [];}
function Add(xs:Array<Box<string>>,p:Box<string>):boolean{return arrayBoxPush(xs,p);}
function Reserve(xs:Array<Box<string>>):boolean{return arrayBoxReserve(xs,16);}
function Transfer(d:Array<Box<string>>,s:Array<Box<string>>):boolean{return arrayBoxTransferAll(d,s);}
function Exchange(d:Array<Box<string>>,s:Array<Box<string>>):boolean{return arrayBoxExchange(d,s,0,0);}
function Count(xs:Array<Box<string>>):int64{return arrayBoxCountIf(xs,(v:string):boolean=>len(v)>0);}
function RetainNone(xs:Array<Box<string>>):int64{return arrayBoxRetain(xs,(v:string):boolean=>false);}
function Clear(xs:Array<Box<string>>):int64{return arrayBoxClear(xs);}
function Write(xs:Array<Box<string>>):boolean{return arrayBoxWrite(xs,0,"changed-long-string-payload-0123456789012345678901234567890123456789");}
function result():int64{return 0;}`

func TestCPPFrontendStringOwnerAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": stringOwnerAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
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
int main(){for(int i=0;i<128;++i){
 {const auto start=allocations,freed=releases;{
 auto p=${Make}();if(allocations-start!=2||releases!=freed)return 1;
 const auto a=allocations,f=releases;
 auto snapshot=${Read}(p);if(allocations!=a+1||releases!=f)return 2;
 const auto b=allocations,g=releases;
 ${Rewrite}(p);if(allocations!=b+1||releases!=g+1)return 3;
 if(snapshot!="initial-long-string-payload-0123456789012345678901234567890123456789")return 4;
 auto d=${Empty}();auto s=${Empty}();if(!${Reserve}(d)||!${Reserve}(s))return 5;
 const auto ready=allocations,rf=releases;
 if(!${Add}(s,std::move(p))||allocations!=ready||releases!=rf)return 6;
 if(!${Transfer}(d,s)||allocations!=ready||releases!=rf)return 7;
 if(${Clear}(d)!=1||allocations!=ready||releases!=rf+2)return 8;
 }if(allocations-start!=releases-freed)return 9;}
 {const auto start=allocations,freed=releases;{
 auto d=${Empty}();auto s=${Empty}();if(!${Reserve}(d)||!${Reserve}(s))return 10;
 auto p=${Make}();auto q=${Make}();if(!${Add}(d,std::move(p))||!${Add}(s,std::move(q)))return 11;
 const auto a=allocations,f=releases;
 if(!${Exchange}(d,s)||allocations!=a||releases!=f)return 12;
 if(!${Write}(d)||allocations!=a+1||releases!=f+1)return 13;
 const auto cb=allocations,cf=releases;
 if(${Count}(d)!=1||allocations!=cb+1||releases!=cf+1)return 15;
 const auto rb=allocations,rf=releases;
 if(${RetainNone}(d)!=1||allocations!=rb+1||releases!=rf+3)return 16;
 }if(allocations-start!=releases-freed)return 14;}
 }std::puts("ok");}
`)
	if strings.Contains(h, "${") {
		t.Fatal("unresolved harness symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 × two lifecycles: long literal boxing adds one Box and one character buffer; reads add one independent buffer; rewrite adds/replaces one buffer; prepared insertion/transfer/exchange add no allocation/release; clear releases Box and characters; callbacks make exactly one value snapshot per long payload; all allocations balance")
}
