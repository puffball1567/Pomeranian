package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedArraySpliceAllocationSource = `
type Owners=Array<Box<int64>>;type Edit={ok:boolean;removed:Owners};
function Make():Owners{return [box(1),box(2),box(3),box(4),box(5)];}
function Empty():Owners{return [];}
function Reserve(a:Owners):boolean{return arrayBoxReserve(a,16);}
function Replace(a:Owners,p:Box<int64>,q:Box<int64>):Edit{return a.splice(1,2,p,q);}
function Insert(a:Owners,p:Box<int64>,q:Box<int64>):Edit{return a.splice(0,0,p,q);}
function One(a:Owners,p:Box<int64>):Edit{return a.splice(0,0,p);}
function Noop(a:Owners):Edit{return a.splice(9223372036854775807,-9223372036854775808);}
function Clear(r:Edit):int64{return r.removed.erase(0);}
type Words=Array<Box<string>>;type WordEdit={ok:boolean;removed:Words};
function MakeWords():Words{return [box("first-long-owned-string-012345678901234567890"),box("second-long-owned-string-012345678901234567890"),box("third-long-owned-string-012345678901234567890")];}
function WordP():Box<string>{return box("inserted-long-owned-string-012345678901234567890");}
function WordQ():Box<string>{return box("another-long-owned-string-012345678901234567890");}
function ReplaceWords(a:Words,p:Box<string>,q:Box<string>):WordEdit{return a.splice(0,2,p,q);}
function result():int64{return 0;}`

func TestCPPFrontendOwnedArraySpliceAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedArraySpliceAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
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
 auto xs=${Make}();if(!${Reserve}(xs))return 1;const auto cap=xs.capacity();const auto original=xs.at(1).borrow();kir_owned_scalar<std::int64_t> p{20},q{22};const auto incoming=p.borrow();const auto a=allocations,f=releases;
 auto out=${Replace}(xs,std::move(p),std::move(q));if(!out.F0||out.F1.size()!=2||xs.size()!=5||xs.capacity()!=cap||!out.F1.at(0).borrow().same(original)||!xs.at(1).borrow().same(incoming)||!Counts(allocations-a==1&&releases==f))return 2;
 const auto b=allocations,g=releases;if(${Clear}(out)!=2||!out.F1.empty()||!Counts(allocations==b&&releases-g==2))return 3;
 const auto c=allocations,j=releases;auto none=${Noop}(xs);if(!none.F0||!none.F1.empty()||xs.capacity()!=cap||!Counts(allocations==c&&releases==j))return 4;
 kir_owned_scalar<std::int64_t> r{30},s{12};const auto inserted=r.borrow();const auto d=allocations,l=releases;
 auto insert=${Insert}(xs,std::move(r),std::move(s));if(!insert.F0||!insert.F1.empty()||xs.size()!=7||xs.capacity()!=cap||!xs.at(0).borrow().same(inserted)||!Counts(allocations==d&&releases==l))return 5;
 auto empty=${Empty}();kir_owned_scalar<std::int64_t> v{42};const auto vid=v.borrow();const auto e=allocations,o=releases;
 auto grew=${One}(empty,std::move(v));if(!grew.F0||!grew.F1.empty()||empty.size()!=1||!empty.at(0).borrow().same(vid)||!Counts(allocations-e==1&&releases==o))return 6;
 auto words=${MakeWords}();auto wp=${WordP}();auto wq=${WordQ}();const auto wordCap=words.capacity();const auto wid=words.at(0).borrow(),win=wp.borrow();const auto wa=allocations,wf=releases;
 auto selected=${ReplaceWords}(words,std::move(wp),std::move(wq));if(!selected.F0||selected.F1.size()!=2||words.size()!=3||words.capacity()!=wordCap||!selected.F1.at(0).borrow().same(wid)||!words.at(0).borrow().same(win)||!Counts(allocations-wa==1&&releases==wf))return 7;
 if(selected.F1.at(0).read()!="first-long-owned-string-012345678901234567890"||words.at(0).read()!="inserted-long-owned-string-012345678901234567890")return 8;
 }if(!Counts(allocations-before==releases-freed))return 9;
 }std::puts("ok");}
`)
	if strings.Contains(h, "${") {
		t.Fatal("unresolved symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan"})
	// Valgrind replaces global new/delete. Cost counters run in native/sanitized
	// builds; its separate harness retains all functional and memory checks.
	memory := strings.Replace(h, "check_counts=true", "check_counts=false", 1)
	if memory == h {
		t.Fatal("missing counter mode")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), memory...)), "", "ok\n", []string{"valgrind"})
	t.Log("128 lifecycles: one removed-buffer allocation without owner/payload clones; reserved insertion/no-op allocate/release nothing; source growth only allocates its vector; original/transferred/inserted identities and capacities retained with balanced automatic cleanup; full Valgrind checks the same operations independently of counters")
}
