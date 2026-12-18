package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedArrayCloneAllocationSource = `type Owners=Array<Box<int64>>;
function Make(n:int64):Owners{return [box(n),box(n+1),box(n+2)];}
function Copy(xs:Owners):Owners{return xs.clone();}
function Range(xs:Owners,a:int64,b:int64):Owners{return xs.cloneRange(a,b);}
function Values(xs:Owners):Array<int64>{return xs.toValues();}
type Words=Array<Box<string>>;
function MakeWords():Words{return [box("long-owned-string-012345678901234567890")];}
function CopyWords(xs:Words):Words{return xs.clone();}
function ValuesWords(xs:Words):Array<string>{return xs.toValues();}
function result():int64{return 0;}`

func TestCPPFrontendOwnedArrayClonesAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedArrayCloneAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var replacements []string
	for _, f := range m.Functions {
		replacements = append(replacements, "${"+f.Name+"}", f.Symbol)
	}
	h := strings.NewReplacer(replacements...).Replace(`#include <cstdlib>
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
int main(){for(std::int64_t n=0;n<128;++n){const auto before=allocations,freed=releases;{
 auto xs=${Make}(n);const auto cap=xs.capacity();const auto id=xs.at(0).borrow();const auto a=allocations,f=releases;
 auto copy=${Copy}(xs);if(copy.size()!=3||copy.at(0).borrow().same(id)||!xs.at(0).borrow().same(id)||!Counts(allocations-a==4&&releases==f))return 1;
 const auto b=allocations;auto ranged=${Range}(xs,-2,3);if(ranged.size()!=2||ranged.at(0).borrow().same(xs.at(1).borrow())||!Counts(allocations-b==3))return 2;
 const auto c=allocations;auto values=${Values}(xs);if(values.size()!=3||!Counts(allocations-c==1))return 3;
 const auto d=allocations;auto empty=${Range}(xs,2,1);if(!empty.empty()||empty.capacity()!=0||!Counts(allocations==d))return 4;
 copy.at(0).write(90);ranged.at(0).write(91);xs.at(2).write(92);if(xs.at(0).read()!=n||xs.at(1).read()!=n+1||values.at(2)!=n+2||copy.at(2).read()!=n+2||xs.capacity()!=cap)return 5;
 auto words=${MakeWords}();const auto wa=allocations,wf=releases;auto wc=${CopyWords}(words);if(wc.at(0).borrow().same(words.at(0).borrow())||!Counts(allocations-wa==3&&releases==wf))return 6;
 const auto wb=allocations;auto snapshot=${ValuesWords}(words);if(!Counts(allocations-wb==2))return 7;
 words.at(0).write("changed-source");if(wc.at(0).read()!=snapshot.at(0)||snapshot.at(0)!="long-owned-string-012345678901234567890")return 8;
 }if(!Counts(allocations-before==releases-freed))return 9;
 }std::puts("ok");}
`)
	if strings.Contains(h, "${") {
		t.Fatal("unresolved symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), h...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan"})
	memory := strings.Replace(h, "check_counts=true", "check_counts=false", 1)
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), memory...)), "", "ok\n", []string{"valgrind"})
	t.Log("128 lifecycles: exact explicit-copy allocations, independent owner identities, retained source capacity, empty-copy allocation avoidance, balanced cleanup; same workload independently checked with full Valgrind")
}
