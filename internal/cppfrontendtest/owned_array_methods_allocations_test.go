package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedArrayMethodAllocationSource = `type Owners=Array<Box<int64>>;
function Make(n:int64):Owners{return [box(n),box(n+1),box(n+2)];}
function NewBox(n:int64):Box<int64>{return box(n);}
function Reserve(xs:Owners,n:int64):boolean{return xs.reserve(n);}
function Capacity(xs:Owners):int64{return xs.capacity();}
function Push(xs:Owners,p:Box<int64>):boolean{return xs.push(p);}
function Insert(xs:Owners,i:int64,p:Box<int64>):boolean{return xs.insert(i,p);}
function Write(xs:Owners,i:int64,v:int64):boolean{return xs.write(i,v);}
function Replace(xs:Owners,i:int64,p:Box<int64>):boolean{return xs.replace(i,p);}
function Swap(xs:Owners,i:int64,j:int64):boolean{return xs.swap(i,j);}
function Move(xs:Owners,i:int64,j:int64):boolean{return xs.move(i,j);}
function Remove(xs:Owners,i:int64):{ok:boolean;value:int64}{return xs.removeAt(i);}
function Pop(xs:Owners):{ok:boolean;value:int64}{return xs.pop();}
function Shift(xs:Owners):{ok:boolean;value:int64}{return xs.shift();}
function Truncate(xs:Owners,n:int64):boolean{return xs.truncate(n);}
function Clear(xs:Owners):int64{return xs.clear();}
function result():int64{return 0;}`

func TestCPPFrontendOwnedArrayMethodsAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedArrayMethodAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
	for _, f := range kir.InferOwnership(m).Functions {
		if len(f.Parameters) > 0 && f.Name != "Make" && f.Name != "NewBox" {
			want := kir.OwnershipBorrowMut
			if f.Name == "Capacity" {
				want = kir.OwnershipBorrow
			}
			if f.Parameters[0].Ownership != want {
				t.Fatal("receiver ownership", f.Name)
			}
			if f.Name == "Push" || f.Name == "Insert" || f.Name == "Replace" {
				if f.Parameters[len(f.Parameters)-1].Ownership != kir.OwnershipConsume {
					t.Fatal("incoming must be consumed", f.Name)
				}
			}
		}
	}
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
 auto xs=${Make}(n);if(!${Reserve}(xs,16))return 1;const auto cap=${Capacity}(xs);const auto id=xs.at(0).borrow();
 auto p=${NewBox}(n+3);const auto pid=p.borrow();const auto a=allocations,f=releases;
 if(!${Push}(xs,std::move(p))||xs.size()!=4||!xs.at(3).borrow().same(pid)||!Counts(allocations==a&&releases==f))return 2;
 auto q=${NewBox}(n+4);const auto qid=q.borrow();const auto b=allocations,g=releases;
 if(!${Insert}(xs,1,std::move(q))||!xs.at(1).borrow().same(qid)||!Counts(allocations==b&&releases==g))return 3;
 if(!${Write}(xs,0,42)||!xs.at(0).borrow().same(id)||!Counts(allocations==b&&releases==g))return 4;
 auto replacement=${NewBox}(n+5);const auto rid=replacement.borrow();const auto c=allocations,h=releases;
 if(!${Replace}(xs,1,std::move(replacement))||!xs.at(1).borrow().same(rid)||!Counts(allocations==c&&releases==h+1))return 5;
 const auto d=allocations,j=releases;if(!${Swap}(xs,0,4)||!${Move}(xs,4,1)||!xs.at(1).borrow().same(id)||!Counts(allocations==d&&releases==j))return 6;
 const auto removed=${Remove}(xs,1);const auto popped=${Pop}(xs);const auto shifted=${Shift}(xs);
 if(!removed.F0||removed.F1!=42||!popped.F0||popped.F1!=n+2||!shifted.F0||shifted.F1!=n+3||xs.size()!=2||!Counts(allocations==d&&releases==j+3))return 7;
 auto invalid=${NewBox}(n+6);const auto e=allocations,k=releases;
 if(${Insert}(xs,-1,std::move(invalid))||!Counts(allocations==e&&releases==k+1))return 8;
 if(!${Truncate}(xs,1)||${Clear}(xs)!=1||${Clear}(xs)!=0||${Pop}(xs).F0||${Shift}(xs).F0||${Remove}(xs,0).F0||${Reserve}(xs,-1)||${Capacity}(xs)!=cap||!Counts(allocations==e&&releases==k+3))return 9;
 }if(!Counts(allocations-before==releases-freed))return 10;
 }std::puts("ok");}
`)
	if strings.Contains(h, "${") {
		t.Fatal("unresolved symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), h...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan"})
	memory := strings.Replace(h, "check_counts=true", "check_counts=false", 1)
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), memory...)), "", "ok\n", []string{"valgrind"})
	t.Log("128 lifecycles: prepared mutations allocate no storage, incoming identities transfer, writes keep identity, replacement/extraction/rejected insertion release exact owners, capacity is retained and cleanup balances; independent full Valgrind checks identical values and identities")
}
