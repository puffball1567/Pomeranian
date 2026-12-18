package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedArrayCallbackAllocationSource = `
function Make(n:int64):Array<Box<int64>>{return [box(n),box(n+1),box(n+2),box(n+3),box(n+4)];}
function Step(v:int64,i:int64):int64{return v+i;}
function Odd(v:int64,i:int64):boolean{return i%2!=0;}
function Transform(xs:Array<Box<int64>>):int64{return arrayBoxTransform(xs,Step);}
function TransformVia(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>int64):int64{return arrayBoxTransform(xs,cb??Step);}
function RetainVia(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>boolean):int64{return arrayBoxRetain(xs,cb??Odd);}
function CountVia(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>boolean):int64{return arrayBoxCountIf(xs,cb??Odd);}
function Count(xs:Array<Box<int64>>):int64{return arrayBoxCountIf(xs,Odd);}
function Retain(xs:Array<Box<int64>>):int64{return arrayBoxRetain(xs,Odd);}
function KeepAll(xs:Array<Box<int64>>):int64{return arrayBoxRetain(xs,(v:int64):boolean=>true);}
function KeepNone(xs:Array<Box<int64>>):int64{return arrayBoxRetain(xs,(v:int64):boolean=>false);}
function From(xs:Array<Box<int64>>,limit:int64):int64{const bound=limit;return arrayBoxRetain(xs,(v:int64):boolean=>v>=bound);}
function Fill(xs:Array<Box<int64>>,value:int64):int64{const replacement=value;return arrayBoxTransform(xs,(v:int64):int64=>replacement);}
function Reserve(xs:Array<Box<int64>>):boolean{return arrayBoxReserve(xs,16);}
function Capacity(xs:Array<Box<int64>>):int64{return arrayBoxCapacity(xs);}
function Read(xs:Array<Box<int64>>,i:int64):int64{return arrayBoxRead(xs,i).value;}
function result():int64{return 0;}`

func TestCPPFrontendOwnedArrayCallbackAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedArrayCallbackAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
	for _, f := range kir.InferOwnership(m).Functions {
		if f.Name == "Count" && f.Parameters[0].Ownership != kir.OwnershipBorrow {
			t.Fatal("count must borrow readonly")
		}
		if f.Name == "Transform" || f.Name == "Retain" || f.Name == "From" || f.Name == "Fill" {
			if f.Parameters[0].Ownership != kir.OwnershipBorrowMut {
				t.Fatal("callback mutation must forward", f.Name)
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
	h := strings.NewReplacer(replacements...).Replace(`
#include <cstdlib>
#include <cstdio>
static std::size_t allocations=0,releases=0;
static std::int64_t visits=0,trace=0;
static std::int64_t TrackStep(std::int64_t v,std::int64_t i) noexcept {++visits;trace=trace*10+i;return v+i;}
static bool TrackOdd(std::int64_t,std::int64_t i) noexcept {++visits;trace=trace*10+i;return i%2!=0;}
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
 auto xs=${Make}(n);if(!${Reserve}(xs))return 1;
 const auto a=allocations,f=releases;const auto cap=${Capacity}(xs);
 visits=0;trace=0;
 if(${CountVia}(xs,TrackOdd)!=2||visits!=5||trace!=1234)return 15;
 visits=0;trace=0;
 if(${TransformVia}(xs,TrackStep)!=5||visits!=5||trace!=1234||allocations!=a||releases!=f)return 2;
 if(${Read}(xs,0)!=n||${Read}(xs,4)!=n+8)return 3;
 visits=0;trace=0;
 if(${RetainVia}(xs,TrackOdd)!=3||visits!=5||trace!=1234||allocations!=a||releases!=f+3)return 4;
 if(${Read}(xs,0)!=n+2||${Read}(xs,1)!=n+6)return 5;
 if(${KeepAll}(xs)!=0||${Count}(xs)!=1||allocations!=a||releases!=f+3)return 6;
 if(${KeepNone}(xs)!=2||allocations!=a||releases!=f+5)return 7;
 visits=0;trace=0;
 if(${CountVia}(xs,TrackOdd)!=0||${TransformVia}(xs,TrackStep)!=0||${RetainVia}(xs,TrackOdd)!=0||${Capacity}(xs)!=cap||visits!=0||trace!=0)return 8;
 if(allocations!=a||releases!=f+5)return 9;
 }if(allocations-start!=releases-freed)return 10;}
 {const auto start=allocations,freed=releases;{
 auto xs=${Make}(n);const auto a=allocations,f=releases;const auto cap=${Capacity}(xs);
 if(${From}(xs,n+2)!=2||allocations!=a||releases!=f+2)return 11;
 if(${Fill}(xs,n+100)!=3||allocations!=a||releases!=f+2)return 12;
 if(${Read}(xs,0)!=n+100||${Read}(xs,2)!=n+100||${Capacity}(xs)!=cap)return 13;
 }if(allocations-start!=releases-freed)return 14;}
 }std::puts("ok");}
`)
	if strings.Contains(h, "${") {
		t.Fatal("unresolved symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 × two lifecycles: transform/count allocate and release nothing; retain allocates nothing, releases exactly removed Boxes and preserves capacity; scalar captures allocate nothing; all lifecycles balance")
}
