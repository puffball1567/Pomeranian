package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func testNumericWorkerAllocation(t *testing.T) {
	m := standardTextModule(t, numericWorkerFiles(), "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	work := ""
	for _, f := range m.Functions {
		if strings.HasSuffix(f.Name, "_Work") {
			work = f.Symbol
		}
	}
	if work == "" {
		t.Fatal("worker missing")
	}
	h := fmt.Sprintf(`
#include <cstdlib>
#include <cstdio>
static std::size_t allocations=0,releases=0;
[[gnu::noinline]] void* operator new(std::size_t size){if(void* p=std::malloc(size?size:1)){++allocations;return p;}throw std::bad_alloc();}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept{if(p){++releases;}std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept{if(p){++releases;}std::free(p);}
struct Snapshot{bool F0;std::uint64_t F1;};
int main(){for(std::uint64_t i=0;i<128;++i){const auto a=allocations,d=releases;{
 auto pipe=kir_channel_new<std::uint64_t>(%d);if(!pipe){return 1;}
 kir_channel_send(pipe,UINT64_C(0x7ff0000000000000)|i);kir_channel_send(pipe,UINT64_C(0x7f800000)|i);kir_channel_send(pipe,UINT64_C(0x8000000000000000)|i);kir_channel_send(pipe,i%%4);
 const auto before=allocations,freed=releases;
 if(%s(pipe)!=%d){return 2;}
 for(int field=0;field<%d;++field){if(!kir_channel_receive<Snapshot>(pipe).F0){return 3;}}
 kir_channel_close(pipe);if(kir_channel_receive<Snapshot>(pipe).F0){return 4;}
 if(allocations!=before||releases!=freed){return 5;}
 }if(allocations-a!=releases-d){return 6;}}
 std::puts("ok");}
`, numericWorkerQueue, work, numericWorkerFields, numericWorkerFields)
	// Invoke the validated worker body synchronously to isolate scalar computation,
	// snapshot copies and fixed queue operations from native thread-launch costs.
	checkMapNativeModes(t, append(cpp, []byte(h)...), "", "ok\n", []string{"O0", "O2", "gcc"}, "-pthread", "-fsanitize=float-cast-overflow")
	t.Log("128 complete numeric-worker bodies after queue setup: no additional heap allocation/release; enclosing allocations balance")
}
