package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedArrayMapAllocationSource = `
function Make(n:int64):Array<Box<int64>>{return [box(n),box(n+1),box(n+2),box(n+3),box(n+4)];}
function Empty():Array<Box<int64>>{return [];}
function Scalar(v:int64,i:int64):int64{return v;}
function Pair(v:int64,i:int64):[2]int64{return [v,i];}
function Zero(v:int64,i:int64):[0]int64{return [];}
function Chunk(v:int64,i:int64):Array<int64>{return [v,i];}
function Text(v:int64,i:int64):string{return formatInteger(v);}
function TextPair(v:int64,i:int64):[2]string{return [formatInteger(v),"extra"];}
function MapValues(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>int64):Array<int64>{return arrayBoxMap(xs,cb??Scalar);}
function Fixed(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>[2]int64):Array<int64>{return arrayBoxFlatMap(xs,cb??Pair);}
function EmptyChunks(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>[0]int64):Array<int64>{return arrayBoxFlatMap(xs,cb??Zero);}
function Dynamic(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>Array<int64>):Array<int64>{return arrayBoxFlatMap(xs,cb??Chunk);}
function MapText(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>string):Array<string>{return arrayBoxMap(xs,cb??Text);}
function FlatText(xs:Array<Box<int64>>,cb:(v:int64,i:int64)=>[2]string):Array<string>{return arrayBoxFlatMap(xs,cb??TextPair);}
function Reserve(xs:Array<Box<int64>>):boolean{return arrayBoxReserve(xs,16);}
function Capacity(xs:Array<Box<int64>>):int64{return arrayBoxCapacity(xs);}
function Read(xs:Array<Box<int64>>,i:int64):int64{return arrayBoxRead(xs,i).value;}
function result():int64{return 0;}`

func TestCPPFrontendOwnedArrayMapAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": ownedArrayMapAllocationSource}, "main.kirsrc", sourcecompiler.Options{})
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
static std::uint64_t trace=0;static std::int64_t visits=0,base=0;static bool bad=false;
static void Visit(std::int64_t v,std::int64_t i) noexcept {++visits;trace=trace*10+static_cast<std::uint64_t>(i+1);if(v!=base+i)bad=true;}
static std::int64_t Track(std::int64_t v,std::int64_t i) noexcept {Visit(v,i);return v;}
static std::array<std::int64_t,2> TrackPair(std::int64_t v,std::int64_t i) noexcept {Visit(v,i);return {v,i};}
static std::array<std::int64_t,0> TrackZero(std::int64_t v,std::int64_t i) noexcept {Visit(v,i);return {};}
static std::vector<std::int64_t> TrackChunk(std::int64_t v,std::int64_t i) noexcept {Visit(v,i);return {v,i};}
static std::string TrackText(std::int64_t v,std::int64_t i) noexcept {Visit(v,i);return std::string(128,static_cast<char>('a'+i));}
static std::array<std::string,2> TrackTextPair(std::int64_t v,std::int64_t i) noexcept {Visit(v,i);return {std::string(128,static_cast<char>('a'+i)),std::string(128,'z')};}
[[gnu::noinline]] void* operator new(std::size_t n){if(void* p=std::malloc(n?n:1)){++allocations;return p;}throw std::bad_alloc();}
[[gnu::noinline]] void* operator new(std::size_t n,const std::nothrow_t&) noexcept {if(void* p=std::malloc(n?n:1)){++allocations;return p;}return nullptr;}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,const std::nothrow_t&) noexcept {if(p)++releases;std::free(p);}
int main(){for(std::int64_t n=0;n<128;++n){
 const auto start=allocations,freed=releases;{
 auto xs=${Make}(n);if(!${Reserve}(xs))return 1;const auto cap=${Capacity}(xs);base=n;
 const auto a=allocations,f=releases;visits=0;trace=0;
 {auto out=${MapValues}(xs,Track);if(out.size()!=5||allocations!=a+1||releases!=f||visits!=5||trace!=12345)return 2;out.at(0)=42;}
 if(allocations!=a+1||releases!=f+1)return 3;
 const auto b=allocations,g=releases;visits=0;trace=0;
 {const auto out=${Fixed}(xs,TrackPair);if(out.size()!=10||allocations!=b+1||releases!=g||visits!=5||trace!=12345)return 4;for(std::size_t i=0;i<5;++i)if(out.at(2*i)!=n+static_cast<std::int64_t>(i)||out.at(2*i+1)!=static_cast<std::int64_t>(i))return 5;}
 if(allocations!=b+1||releases!=g+1)return 6;
 const auto c=allocations,j=releases;visits=0;trace=0;
 {const auto out=${EmptyChunks}(xs,TrackZero);if(!out.empty()||allocations!=c||releases!=j||visits!=5||trace!=12345)return 7;}
 const auto d=allocations,k=releases;visits=0;trace=0;
 {const auto out=${MapText}(xs,TrackText);if(out.size()!=5||allocations!=d+6||releases!=k||visits!=5||trace!=12345)return 8;for(std::size_t i=0;i<5;++i)if(out.at(i).size()!=128||out.at(i).at(0)!=static_cast<char>('a'+i))return 9;}
 if(allocations!=d+6||releases!=k+6)return 10;
 const auto e=allocations,l=releases;visits=0;trace=0;
 {const auto out=${FlatText}(xs,TrackTextPair);if(out.size()!=10||allocations!=e+11||releases!=l||visits!=5||trace!=12345)return 11;for(std::size_t i=0;i<5;++i)if(out.at(2*i).size()!=128||out.at(2*i).at(0)!=static_cast<char>('a'+i)||out.at(2*i+1).size()!=128||out.at(2*i+1).at(0)!='z')return 12;}
 if(allocations!=e+11||releases!=l+11)return 13;
 visits=0;trace=0;{const auto out=${Dynamic}(xs,TrackChunk);if(out.size()!=10||visits!=5||trace!=12345)return 14;for(std::size_t i=0;i<5;++i)if(out.at(2*i)!=n+static_cast<std::int64_t>(i)||out.at(2*i+1)!=static_cast<std::int64_t>(i))return 15;}
 const auto empty=${Empty}();const auto z=allocations,q=releases;visits=0;trace=0;
 if(!${MapValues}(empty,Track).empty()||!${Fixed}(empty,TrackPair).empty()||!${Dynamic}(empty,TrackChunk).empty()||!${EmptyChunks}(empty,TrackZero).empty()||!${MapText}(empty,TrackText).empty()||!${FlatText}(empty,TrackTextPair).empty()||visits!=0||allocations!=z||releases!=q)return 16;
 for(std::int64_t i=0;i<5;++i)if(${Read}(xs,i)!=n+i)return 17;
 if(bad||${Capacity}(xs)!=cap)return 18;
 }if(allocations-start!=releases-freed)return 19;
 }std::puts("ok");}
`)
	if strings.Contains(h, "${") {
		t.Fatal("unresolved symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 lifecycles: one reserved result allocation for scalar map/fixed flatMap, zero for fixed-empty chunks; exact visits/order; string outputs allocate only their final buffers; empty inputs invoke nothing; original payloads/capacity and balanced cleanup")
}
