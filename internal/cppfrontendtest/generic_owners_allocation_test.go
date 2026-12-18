package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func testGenericOwnerAllocation(t *testing.T) {
	source := `function Fresh(n:int64):Box<int64>{return box(n);}function Id<T>(p:Box<int64>,value:T):T{boxRead(p);return value;}function Step(n:int64):int64{return n+1;}function Exercise(p:Box<int64>):int64{let result=0;for(let i=0;i<64;i++){result=Id<int64>(p,Step(boxRead(p)+i));}return result;}function result():int64{return 0;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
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
int main(){for(std::int64_t i=0;i<128;++i){const auto initial=allocations,initialFreed=releases;
 {auto p=%s(i);const auto before=allocations,freed=releases;
 if(%s(p)!=i+64){return 1;}
 if(allocations!=before||releases!=freed){return 2;}}
 if(allocations-initial!=releases-initialFreed){return 3;}}
 std::puts("ok");}
`, symbols["Fresh"], symbols["Exercise"])
	// Complete allocation hooks are isolated from sanitizer/Memcheck programs.
	checkMapNativeModes(t, append(cpp, []byte(h)...), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 cycles × 64 concrete generic calls per mode: no additional allocation/release during borrowing and balanced observed owner cleanup")
}
