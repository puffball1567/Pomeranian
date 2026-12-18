package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func testNativeArgumentAllocation(t *testing.T) {
	source := `import cpp {Create,Read,Add} from "counter";type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;function Fresh(n:int64):Counter{return Create(n);}function Pass(p:Counter):Counter{return p;}function Mut(p:Counter,n:int64):int64{Add(p,n);return Read(p);}function Take(p:Counter,n:int64):int64{const q=p;return Read(q)+n;}function ReadTemp(p:Counter):int64{return Read(Pass(p));}function MutTemp(p:Counter):int64{return Mut(Pass(p),2);}function TakeTemp(p:Counter):int64{return Take(Pass(p),2);}function SelectTemp(flag:boolean,a:Counter,b:Counter):int64{return Read(flag?a:b);}function result():int64{return 0;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{CPPBindings: ownerArgumentCatalog(t)})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	h := fmt.Sprintf(`
#include <cstdlib>
#include <cstdio>
static std::size_t allocations=0,releases=0;
[[gnu::noinline]] void* operator new(std::size_t size){if(void* p=std::malloc(size?size:1)){++allocations;return p;}throw std::bad_alloc();}
[[gnu::noinline]] void* operator new(std::size_t size,const std::nothrow_t&) noexcept {if(void* p=std::malloc(size?size:1)){++allocations;return p;}return nullptr;}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,const std::nothrow_t&) noexcept {if(p)++releases;std::free(p);}
static native_fixture::Counter NativePass(native_fixture::Counter p) noexcept {return p;}
static std::int64_t NativeReadTemp(native_fixture::Counter p) noexcept {auto temporary=NativePass(std::move(p));return temporary.read();}
static std::int64_t NativeMutTemp(native_fixture::Counter p) noexcept {auto temporary=NativePass(std::move(p));temporary.add(std::int64_t{2});return temporary.read();}
static std::int64_t NativeTake(native_fixture::Counter p) noexcept {auto q=std::move(p);return q.read()+2;}
static std::int64_t NativeTakeTemp(native_fixture::Counter p) noexcept {auto temporary=NativePass(std::move(p));return NativeTake(std::move(temporary));}
static std::int64_t NativeSelect(bool flag,native_fixture::Counter a,native_fixture::Counter b) noexcept {auto temporary=flag?std::move(a):std::move(b);return temporary.read();}
int main(){for(std::int64_t i=0;i<128;++i){
 for(int mode=0;mode<3;++mode){const auto initial=allocations,initialFreed=releases;
  {auto owner=%s(i);const auto before=allocations,freed=releases;const auto moves=native_fixture::moved;
   const auto value=mode==0?%s(std::move(owner)):mode==1?%s(std::move(owner)):%s(std::move(owner));
   if(value!=i+(mode==0?0:2)||allocations!=before||releases-freed!=1||native_fixture::moved-moves!=(mode==2?5:3)||native_fixture::live!=0){return 1;}}
  if(allocations-initial!=releases-initialFreed){return 2;}
  {native_fixture::Counter owner(i);const auto before=allocations,freed=releases;const auto moves=native_fixture::moved;
   const auto value=mode==0?NativeReadTemp(std::move(owner)):mode==1?NativeMutTemp(std::move(owner)):NativeTakeTemp(std::move(owner));
   if(value!=i+(mode==0?0:2)||allocations!=before||releases-freed!=1||native_fixture::moved-moves!=(mode==2?5:3)||native_fixture::live!=0){return 3;}}
  if(allocations-initial!=releases-initialFreed){return 4;}}
 const bool flag=i%%2==0;const auto initial=allocations,initialFreed=releases;
 {auto a=%s(i);auto b=%s(i+1);const auto before=allocations,freed=releases;const auto moves=native_fixture::moved;
  const auto selected=%s(flag,std::move(a),std::move(b));
  if(selected!=i+(flag?0:1)||allocations!=before||releases-freed!=2||native_fixture::moved-moves!=3||native_fixture::live!=0){return 5;}}
 {native_fixture::Counter a(i),b(i+1);const auto before=allocations,freed=releases;const auto moves=native_fixture::moved;
  const auto selected=NativeSelect(flag,std::move(a),std::move(b));
  if(selected!=i+(flag?0:1)||allocations!=before||releases-freed!=2||native_fixture::moved-moves!=3||native_fixture::live!=0){return 6;}}
 if(allocations-initial!=releases-initialFreed){return 7;}}
 std::puts("ok");}
`, symbols["Fresh"], symbols["ReadTemp"], symbols["MutTemp"], symbols["TakeTemp"], symbols["Fresh"], symbols["Fresh"], symbols["SelectTemp"])
	// Complete allocation hooks are isolated from sanitizer/Memcheck programs.
	checkMapNativeModes(t, append(cpp, []byte(h)...), "", "ok\n", []string{"O0", "O2", "gcc"}, "-Itestdata")
	t.Log("128 cycles × four native temporary argument modes per compiler match handwritten C++ ordered locals: no additional heap work, exact 3/3/5/3 enclosing-parameter/factory/consume moves and complete resource cleanup")
}
