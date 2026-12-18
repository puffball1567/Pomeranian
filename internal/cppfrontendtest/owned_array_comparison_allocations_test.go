package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedArrayComparisonAllocationSource = `
function Make(word:string,n:int64):Array<Box<string>>{const a:Array<Box<string>>=[box(word),box(word+" tail"),box(word),box(word+" tail"),box(word)];return slice(a,0,n);}
function One(word:string):Array<Box<string>>{return [box(word)];}
function Same(a:Array<Box<string>>,b:Array<Box<string>>):boolean{return a.sameValues(b);}
function Prefix(a:Array<Box<string>>,b:Array<Box<string>>):boolean{return a.startsWith(b);}
function Suffix(a:Array<Box<string>>,b:Array<Box<string>>):boolean{return a.endsWith(b);}
function Has(a:Array<Box<string>>):boolean{return a.includes("needle-owned-string-012345678901234567890123456789");}
function First(a:Array<Box<string>>):int64{return a.indexOf("needle-owned-string-012345678901234567890123456789");}
function Last(a:Array<Box<string>>):int64{return a.lastIndexOf("needle-owned-string-012345678901234567890123456789");}
function Capacity(a:Array<Box<string>>):int64{return arrayBoxCapacity(a);}
function Read(a:Array<Box<string>>,i:int64):string{return a.read(i).value;}
function result():int64{return 0;}`

func TestCPPFrontendOwnedArrayComparisonAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedArrayComparisonAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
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
 const auto n=k%6;
 const std::string word="needle-owned-string-012345678901234567890123456789",different="other-owned-string-012345678901234567890123456789";
 const auto xs=${Make}(word,n),copy=${Make}(word,n),miss=${Make}(different,n),one=${One}(word);const auto cap=${Capacity}(xs),otherCap=${Capacity}(copy);
 const auto a=allocations,f=releases;
 if(!${Same}(xs,copy)||!${Same}(xs,xs)||${Prefix}(xs,one)!=(n!=0)||${Suffix}(xs,one)!=(n!=0&&n%2==1)||${Same}(xs,miss)!=(n==0)||allocations!=a||releases!=f)return 1;
 const auto b=allocations,g=releases;const bool has=${Has}(xs);
 if(has!=(n!=0)||allocations-b>1||releases-g!=allocations-b)return 2;
 const auto c=allocations,j=releases;const auto first=${First}(xs);
 if(first!=(n?0:-1)||allocations-c>1||releases-j!=allocations-c)return 3;
 const auto d=allocations,l=releases;const auto last=${Last}(xs);
 if(last!=(n?(n-1)/2*2:-1)||allocations-d>1||releases-l!=allocations-d)return 4;
 const auto e=allocations,o=releases;
 if(${Has}(miss)||allocations-e>1||releases-o!=allocations-e)return 5;
 if(${Capacity}(xs)!=cap||${Capacity}(copy)!=otherCap)return 6;
 for(std::int64_t i=0;i<n;++i)if(${Read}(xs,i)!=(i%2?word+" tail":word)||${Read}(copy,i)!=(i%2?word+" tail":word))return 7;
 }if(allocations-before!=releases-freed)return 8;
 }std::puts("ok");}
`)
	if strings.Contains(h, "${") {
		t.Fatal("unresolved symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	t.Log("128 long-string lifecycles: zero comparison allocations/releases; at most one needle materialization per value search independent of candidate count, balanced query/scope cleanup, empty/self/hit/miss behavior and original payloads/capacities retained")
}
