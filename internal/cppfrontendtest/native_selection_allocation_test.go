package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func testNativeSelectionAllocation(t *testing.T) {
	source := `import cpp {Create,Read} from "counter";type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;function Fresh(n:int64):Counter{return Create(n);}function Pick(flag:boolean,a:Counter,b:Counter):Counter{return flag?a:b;}function result():int64{return 0;}`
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
void* operator new(std::size_t size){if(void* p=std::malloc(size?size:1)){++allocations;return p;}throw std::bad_alloc();}
void* operator new(std::size_t size,const std::nothrow_t&) noexcept {if(void* p=std::malloc(size?size:1)){++allocations;return p;}return nullptr;}
// @frees(p)
void operator delete(void* p) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
void operator delete(void* p,std::size_t) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
void operator delete(void* p,const std::nothrow_t&) noexcept {if(p)++releases;std::free(p);}
static native_fixture::Counter NativePick(bool flag,native_fixture::Counter a,native_fixture::Counter b) noexcept {return flag?std::move(a):std::move(b);}
int main(){for(std::int64_t i=0;i<128;++i){const bool flag=i%%2==0;const auto initial=allocations,initialFreed=releases;
 {auto a=%s(i);auto b=%s(i+1);const auto before=allocations,freed=releases;const auto moves=native_fixture::moved;
 {auto selected=%s(flag,std::move(a),std::move(b));
 if(selected.get().read()!=i+(flag?0:1)){return 1;}
 if(allocations!=before||releases-freed!=1||native_fixture::moved-moves!=3){return 2;}}
 if(releases-freed!=2){return 3;}}
 if(allocations-initial!=releases-initialFreed||native_fixture::live!=0){return 4;}
 {native_fixture::Counter a(i),b(i+1);const auto before=allocations,freed=releases;const auto moves=native_fixture::moved;
 {auto selected=NativePick(flag,std::move(a),std::move(b));
 if(selected.read()!=i+(flag?0:1)){return 5;}
 if(allocations!=before||releases-freed!=1||native_fixture::moved-moves!=3){return 6;}}}
 if(native_fixture::live!=0||allocations-initial!=releases-initialFreed){return 7;}}
 std::puts("ok");}
`, symbols["Fresh"], symbols["Fresh"], symbols["Pick"])
	// Complete allocation hooks are isolated from sanitizer/Memcheck programs.
	checkMapNativeModes(t, append(cpp, []byte(h)...), "", "ok\n", []string{"O0", "O2", "gcc"}, "-Itestdata")
	t.Log("128 native selection cycles per mode match handwritten C++: zero allocation in selection, three parameter/result moves, timely unselected release and balanced full cleanup")
}
