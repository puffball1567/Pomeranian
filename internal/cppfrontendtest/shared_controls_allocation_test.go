package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func testSharedControlAllocation(t *testing.T) {
	source := strings.ReplaceAll(sharedControlHelpers, "export function", "function") + `function result():int64{return 0;}`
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
// @frees(p)
void operator delete(void* p) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
void operator delete(void* p,std::size_t) noexcept {::operator delete(p);}
int main(){for(int i=0;i<128;++i){const auto before=allocations,freed=releases;
 auto a=kir_make_shared<std::int64_t>(i);if(!a)return 1;
 auto w=std::weak_ptr<const std::int64_t>(a);auto b=%s(a,64);auto c=%s(a,i%%2==0);
 if(allocations!=before+1||!kir_shared_equal(a,b)||!kir_shared_equal(a,c))return 2;
 a={};b={};if(w.expired())return 3;c={};if(!w.expired()||releases!=freed)return 4;
 w={};if(releases!=freed+1)return 5;}
 std::puts("ok");}
`, symbols["LoopCopy"], symbols["Retain"])
	// Allocator interposition is kept separate from sanitizer/Memcheck programs.
	checkMapNativeModes(t, append(cpp, []byte(h)...), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 cycles per mode: one shared allocation, 64 source-loop alias/weak-copy iterations with no new allocation, retained return and last-weak cleanup")
}
