package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedArraySegmentAllocationSource = `
function Make():Array<Box<int64>>{return [box(1),box(2),box(3),box(4),box(5)];}
function Take(a:Array<Box<int64>>,b:int64,c:int64):Array<Box<int64>>{return a.extract(b,c);}
function Erase(a:Array<Box<int64>>,b:int64,c:int64):int64{return a.erase(b,c);}
function Rotate(a:Array<Box<int64>>,p:int64):int64{return a.rotateAt(p);}
function Words():Array<Box<string>>{return [box("first-long-owned-string-012345678901234567890"),box("second-long-owned-string-012345678901234567890"),box("third-long-owned-string-012345678901234567890")];}
function TakeWords(a:Array<Box<string>>):Array<Box<string>>{return a.extract(1);}
function EraseWords(a:Array<Box<string>>):int64{return a.erase(0,1);}
function RotateWords(a:Array<Box<string>>):int64{return a.rotateAt(-1);}
function result():int64{return 0;}`

func TestCPPFrontendOwnedArraySegmentsAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedArraySegmentAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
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
static constexpr bool check_counts=true;
static bool Counts(bool condition) noexcept {return !check_counts||condition;}
[[gnu::noinline]] void* operator new(std::size_t n){if(void* p=std::malloc(n?n:1)){++allocations;return p;}throw std::bad_alloc();}
[[gnu::noinline]] void* operator new(std::size_t n,const std::nothrow_t&) noexcept {if(void* p=std::malloc(n?n:1)){++allocations;return p;}return nullptr;}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,const std::nothrow_t&) noexcept {if(p)++releases;std::free(p);}
int main(){for(int k=0;k<128;++k){const auto before=allocations,freed=releases;{
 auto xs=${Make}();const auto cap=xs.capacity();const auto id=xs.at(2).borrow();const auto a=allocations,f=releases;
 auto out=${Take}(xs,1,4);if(!Counts(allocations-a==1&&releases==f)||xs.size()!=2||out.size()!=3||xs.capacity()!=cap||!out.at(1).borrow().same(id))return 1;
 const auto b=allocations,g=releases;if(${Erase}(xs,0,1)!=1||!Counts(allocations==b&&releases-g==1))return 2;
 const auto c=allocations,h=releases;const auto outCap=out.capacity();if(${Rotate}(out,1)!=3||!Counts(allocations==c&&releases==h)||out.capacity()!=outCap||!out.at(0).borrow().same(id))return 3;
 const auto d=allocations,j=releases;auto empty=${Take}(out,2,1);if(!empty.empty()||!Counts(allocations==d&&releases==j)||out.size()!=3)return 4;
 const auto e=allocations,l=releases;if(${Erase}(out,0,3)!=3||!Counts(allocations==e&&releases-l==3)||out.capacity()!=outCap)return 5;
 auto words=${Words}();const auto wordCap=words.capacity();const auto wordID=words.at(1).borrow();const auto wa=allocations,wf=releases;
 auto selected=${TakeWords}(words);if(!Counts(allocations-wa==1&&releases==wf)||selected.size()!=2||words.size()!=1||words.capacity()!=wordCap||!selected.at(0).borrow().same(wordID))return 6;
 const auto wb=allocations,wg=releases;if(${RotateWords}(selected)!=2||!Counts(allocations==wb&&releases==wg)||!selected.at(1).borrow().same(wordID))return 7;
 const auto wc=allocations,wh=releases;if(${EraseWords}(words)!=1||!Counts(allocations==wc&&releases-wh==2))return 8;
 if(selected.at(1).read()!="second-long-owned-string-012345678901234567890")return 9;
 }if(!Counts(allocations-before==releases-freed))return 10;
 }std::puts("ok");}
`)
	if strings.Contains(h, "${") {
		t.Fatal("unresolved symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan"})
	// Valgrind replaces global new/delete and bypasses these counters. Retain
	// the complete functional workload under its independent memory checker.
	memoryHarness := strings.Replace(h, "check_counts=true", "check_counts=false", 1)
	if memoryHarness == h {
		t.Fatal("missing counter mode")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), memoryHarness...)), "", "ok\n", []string{"valgrind"})
	t.Log("128 integer/long-string lifecycles: nonempty extraction allocates exactly one vector buffer and no Box/payload copies; empty extraction/rotation allocate/release nothing; erase releases only removed Box/payload allocations; identities, source capacity and balanced scope cleanup retained")
}
