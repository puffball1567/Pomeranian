package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func testTaskDataLifetime(t *testing.T) {
	source := `function Echo(v:[2]uint64):[2]uint64{return v;}function result():int64{const t:Task<[2]uint64>=null;return 0;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	h := `
#include <atomic>
#include <cstdio>
#include <thread>
static std::atomic<bool> gate{false};
static std::atomic<int> complete{0};
static std::atomic<std::uint64_t> observed{0};
struct Payload{std::array<std::uint64_t,2> words;std::array<std::array<float,2>,2> grid;};
static Payload Work(Payload p) noexcept{while(!gate.load(std::memory_order_acquire)){std::this_thread::yield();}p.words[0]+=1;observed.store(p.words[0],std::memory_order_release);complete.fetch_add(1,std::memory_order_release);return p;}
int main(){for(std::uint64_t i=0;i<64;++i){gate.store(false,std::memory_order_release);{
 Payload p{};p.words={i,i+1};p.grid[0]={1.5f,2.5f};p.grid[1]={3.5f,4.5f};
 auto a=kir_start_task(Work,p);if(!a.valid()){gate.store(true,std::memory_order_release);return 1;}
 auto b=a;a={};p.words[0]=999;gate.store(true,std::memory_order_release);
 }if(complete.load(std::memory_order_acquire)!=static_cast<int>(i+1)||observed.load(std::memory_order_acquire)!=i+1){return 2;}}
 std::puts("ok");}
`
	checkMapNativeModes(t, append(cpp, []byte(h)...), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind", "tsan"}, "-pthread")
}
