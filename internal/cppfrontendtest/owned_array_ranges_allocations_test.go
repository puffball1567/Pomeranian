package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedArrayRangeAllocationSource = `
function Make(n:int64):Array<Box<int64>>{const a:Array<Box<int64>>=[box(1),box(2),box(3),box(4),box(5)];return slice(a,0,n);}
function Fill(a:Array<Box<int64>>):int64{return a.fill(42);}
function Copy(a:Array<Box<int64>>):int64{return a.copyWithin(1,0);}
function Reverse(a:Array<Box<int64>>):int64{return a.reverse();}
function Words(n:int64):Array<Box<string>>{const a:Array<Box<string>>=[box("first-long-owned-string-012345678901234567890"),box("second-long-owned-string-012345678901234567890")];return slice(a,0,n);}
function FillWords(a:Array<Box<string>>):int64{return a.fill(a.read(0).value);}
function CopyWords(a:Array<Box<string>>):int64{return a.copyWithin(1,0);}
function Self(a:Array<Box<string>>):int64{return a.copyWithin(0,0);}
function ReverseWords(a:Array<Box<string>>):int64{return a.reverse();}
function result():int64{return 0;}`

func TestCPPFrontendOwnedArrayRangesAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedArrayRangeAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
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
int main(){for(std::int64_t k=0;k<128;++k){const auto before=allocations,freed=releases;{
 const auto n=k%6;auto xs=${Make}(n);const auto cap=xs.capacity();const auto a=allocations,f=releases;
 if(${Fill}(xs)!=n||${Copy}(xs)!=(n?n-1:0)||${Reverse}(xs)!=n||allocations!=a||releases!=f||xs.capacity()!=cap)return 1;
 for(const auto& owner:xs)if(owner.read()!=42)return 2;
 auto words=${Words}(2);const auto capWords=words.capacity();const auto b=allocations,g=releases;
 if(${Self}(words)!=2||${ReverseWords}(words)!=2||allocations!=b||releases!=g)return 3;
 const auto left=words.at(0).borrow(),right=words.at(1).borrow();
 if(${FillWords}(words)!=2||!words.at(0).borrow().same(left)||!words.at(1).borrow().same(right))return 4;
 if(${CopyWords}(words)!=1||!words.at(0).borrow().same(left)||!words.at(1).borrow().same(right)||words.capacity()!=capWords)return 5;
 words.at(0).write("independent");if(words.at(1).read()!="second-long-owned-string-012345678901234567890")return 6;
 }if(allocations-before!=releases-freed)return 7;
 }std::puts("ok");}
`)
	if strings.Contains(h, "${") {
		t.Fatal("unresolved symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	t.Log("128 lifecycles: integer mutations allocate/release nothing; string self-copy/reversal allocate/release nothing, fill/copy preserve Box identities and independent payloads, all scope allocations/releases balance")
}
