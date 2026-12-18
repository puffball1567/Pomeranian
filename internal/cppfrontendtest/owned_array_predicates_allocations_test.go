package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedArrayPredicateAllocationSource = `
type Owners=Array<Box<int64>>;
function Make(n:int64):Owners{return [box(n),box(n+1),box(n+2),box(n+3),box(n+4)];}
function Reserve(xs:Owners):boolean{return arrayBoxReserve(xs,16);}
function Odd(v:int64,i:int64):boolean{return i%2==1;}
function Never(v:int64):boolean{return false;}
function Always(v:int64):boolean{return true;}
function Take(xs:Owners):Owners{return xs.extractIf(Odd);}
function Drop(xs:Owners):int64{return xs.removeIf(Odd);}
function TakeNone(xs:Owners):Owners{return xs.extractIf(Never);}
function DropNone(xs:Owners):int64{return xs.removeIf(Never);}
function TakeAll(xs:Owners):Owners{return xs.extractIf(Always);}
type Words=Array<Box<string>>;
function MakeWords():Words{return [box("first-long-owned-string-012345678901234567890"),box("second-long-owned-string-012345678901234567890"),box("third-long-owned-string-012345678901234567890")];}
function WordPick(v:string,i:int64):boolean{return i%2==0&&len(v)>20;}
function TakeWords(xs:Words):Words{return xs.extractIf(WordPick);}
function DropWords(xs:Words):int64{return xs.removeIf(WordPick);}
function result():int64{return 0;}`

func TestCPPFrontendOwnedArrayPredicatesAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedArrayPredicateAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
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
int main(){for(std::int64_t n=0;n<128;++n){const auto before=allocations,freed=releases;{
 auto xs=${Make}(n);if(!${Reserve}(xs))return 1;const auto cap=xs.capacity();const auto selectedID=xs.at(1).borrow(),keptID=xs.at(0).borrow(),lastID=xs.at(4).borrow();const auto a=allocations,f=releases;
 auto picked=${Take}(xs);if(picked.size()!=2||xs.size()!=3||xs.capacity()!=cap||!picked.at(0).borrow().same(selectedID)||!xs.at(0).borrow().same(keptID)||!Counts(allocations-a==1&&releases==f))return 2;
 const auto b=allocations,g=releases;if(${Drop}(xs)!=1||xs.size()!=2||xs.capacity()!=cap||!xs.at(1).borrow().same(lastID)||!Counts(allocations==b&&releases-g==1))return 3;
 const auto c=allocations,j=releases;auto none=${TakeNone}(xs);if(!none.empty()||none.capacity()!=0||${DropNone}(xs)!=0||xs.size()!=2||!Counts(allocations==c&&releases==j))return 4;
 const auto d=allocations,l=releases;auto all=${TakeAll}(xs);if(all.size()!=2||!xs.empty()||xs.capacity()!=cap||!all.at(0).borrow().same(keptID)||!all.at(1).borrow().same(lastID)||!Counts(allocations-d==1&&releases==l))return 5;
 auto words=${MakeWords}();const auto wc=words.capacity();const auto wid=words.at(0).borrow(),survivor=words.at(1).borrow();const auto wa=allocations,wf=releases;
 auto selected=${TakeWords}(words);const auto added=allocations-wa,removed=releases-wf;
 if(selected.size()!=2||words.size()!=1||words.capacity()!=wc||!selected.at(0).borrow().same(wid)||!words.at(0).borrow().same(survivor)||!Counts(added>=1&&added<=4&&removed+1==added))return 6;
 const auto wb=allocations,wg=releases;if(${DropWords}(words)!=1||!words.empty()||words.capacity()!=wc||!Counts(allocations-wb<=1&&releases-wg==(allocations-wb)+2))return 7;
 if(picked.at(0).read()!=n+1||picked.at(1).read()!=n+3||all.at(0).read()!=n||all.at(1).read()!=n+4||selected.at(0).read()!="first-long-owned-string-012345678901234567890")return 8;
 }if(!Counts(allocations-before==releases-freed))return 9;
 }std::puts("ok");}
`)
	if strings.Contains(h, "${") {
		t.Fatal("unresolved symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan"})
	// Valgrind replaces new/delete. The independent memory workload retains
	// values, identities and capacity checks without counter-cost assertions.
	memory := strings.Replace(h, "check_counts=true", "check_counts=false", 1)
	if memory == h {
		t.Fatal("missing counter mode")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), memory...)), "", "ok\n", []string{"valgrind"})
	t.Log("128 lifecycles: one extraction-result allocation on matches, none on misses, zero integer predicate allocations, exact removed-Box releases; bounded per-candidate string snapshots, stable owner identities/source capacities and balanced cleanup; full Valgrind independently checks the same operations")
}
