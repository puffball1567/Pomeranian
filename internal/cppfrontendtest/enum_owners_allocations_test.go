package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

var enumOwnerAllocationSource = func() string {
	var b strings.Builder
	for _, p := range enumProfiles {
		fmt.Fprintf(&b, `type E%s=CppEnum<"native_enums.hpp","enum_fixture::%s",%s>;type Owners%s=Array<Box<E%s>>;`, p.name, p.name, p.source, p.name, p.name)
		b.WriteString(strings.NewReplacer("$N", p.name, "$T", p.source).Replace(`
function Make$N(v:uint64):Box<E$N>{return box(enumFromValue<E$N>($T(v)));}
function Read$N(p:Box<E$N>):uint64{return uint64(enumValue(boxRead(p)));}
function View$N(p:Box<E$N>):uint64{const r=boxRef(p);return uint64(enumValue(refRead(r).value));}
function Write$N(p:Box<E$N>,v:uint64):void{boxWrite(p,enumFromValue<E$N>($T(v)));}
function Move$N(p:Box<E$N>):Box<E$N>{return p;}
function Array$N(v:uint64):Owners$N{return [Make$N(v),Make$N(v+1),Make$N(v+2)];}
function Reserve$N(xs:Owners$N):boolean{return xs.reserve(16);}
function Push$N(xs:Owners$N,p:Box<E$N>):boolean{return xs.push(p);}
function Insert$N(xs:Owners$N,i:int64,p:Box<E$N>):boolean{return xs.insert(i,p);}
function Clone$N(xs:Owners$N):Owners$N{return xs.clone();}
function Extract$N(xs:Owners$N):Owners$N{return xs.extract(1,3);}
`))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}()

func TestCPPFrontendEnumOwnersAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": enumOwnerAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var repl []string
	for _, f := range m.Functions {
		repl = append(repl, "${"+f.Name+"}", f.Symbol)
	}
	var h strings.Builder
	h.WriteString(`
#include <cstdlib>
#include <cstdio>
static std::size_t allocations=0,releases=0;
static constexpr bool check_counts=true;
static bool Counts(bool condition) noexcept{return !check_counts||condition;}
[[gnu::noinline]] void* operator new(std::size_t n){if(void* p=std::malloc(n?n:1)){++allocations;return p;}throw std::bad_alloc();}
[[gnu::noinline]] void* operator new(std::size_t n,const std::nothrow_t&) noexcept {if(void* p=std::malloc(n?n:1)){++allocations;return p;}return nullptr;}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,const std::nothrow_t&) noexcept {if(p)++releases;std::free(p);}
int main(){for(std::uint64_t n=0;n<128;++n){
`)
	for _, p := range enumProfiles {
		code := `{const auto before=allocations,freed=releases;{
 // Volatile factory pointers materialize returned storage before snapshots;
 // optimized new-expression elision must not move creation into a later phase.
 auto volatile create=${Make$N};auto volatile build=${Array$N};auto volatile clone=${Clone$N};auto volatile extract=${Extract$N};
 auto p=create(n);const auto id=p.borrow();const auto a=allocations,f=releases;
 if(${Read$N}(p)!=static_cast<std::uint64_t>(static_cast<$C>(n))||${View$N}(p)!=${Read$N}(p)||!Counts(allocations==a&&releases==f))return 1;
 ${Write$N}(p,n+1);auto q=${Move$N}(std::move(p));if(!q.borrow().same(id)||${Read$N}(q)!=static_cast<std::uint64_t>(static_cast<$C>(n+1))||!Counts(allocations==a&&releases==f))return 2;
 auto xs=build(n);if(!${Reserve$N}(xs))return 3;const auto cap=xs.capacity();const auto first=xs.at(0).borrow(),one=xs.at(1).borrow(),two=xs.at(2).borrow();
 auto incoming=create(n+3);const auto iid=incoming.borrow();const auto b=allocations,g=releases;
 if(!${Push$N}(xs,std::move(incoming))||xs.size()!=4||!xs.at(3).borrow().same(iid)||!Counts(allocations==b&&releases==g))return 4;
 const auto c=allocations,j=releases;auto copy=clone(xs);if(copy.size()!=4||!Counts(allocations-c==5&&releases==j))return 5;
 for(std::size_t i=0;i<4;++i){if(copy.at(i).borrow().same(xs.at(i).borrow())||copy.at(i).read()!=xs.at(i).read())return 6;}
 auto rejected=create(n+4);const auto d=allocations,k=releases;if(${Insert$N}(xs,-1,std::move(rejected))||!Counts(allocations==d&&releases==k+1))return 7;
 const auto e=allocations,l=releases;auto taken=extract(xs);if(taken.size()!=2||xs.size()!=2||xs.capacity()!=cap||!taken.at(0).borrow().same(one)||!taken.at(1).borrow().same(two)||!xs.at(0).borrow().same(first)||!xs.at(1).borrow().same(iid)||!Counts(allocations-e==1&&releases==l))return 8;
 }if(!Counts(allocations-before==releases-freed))return 9;}
`
		cppBase := map[string]string{"int8": "std::int8_t", "int16": "std::int16_t", "int32": "std::int32_t", "int64": "std::int64_t", "uint8": "std::uint8_t", "uint16": "std::uint16_t", "uint32": "std::uint32_t", "uint64": "std::uint64_t"}[p.source]
		h.WriteString(strings.NewReplacer("$N", p.name, "$C", cppBase).Replace(code))
	}
	h.WriteString("}std::puts(\"ok\");}\n")
	probe := strings.NewReplacer(repl...).Replace(h.String())
	if strings.Contains(probe, "${") {
		t.Fatal("unresolved enum owner symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan"}, "-Itestdata")
	memory := strings.Replace(probe, "check_counts=true", "check_counts=false", 1)
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), memory...)), "", "ok\n", []string{"valgrind"}, "-Itestdata")
	t.Log("128 x eight payloads: scalar read/view/write/move allocate nothing after creation; prepared push transfers identity; four-Box clone costs five allocations; failed insert releases one owner; range extraction costs one buffer and preserves identities/capacity; cleanup balances")
}
