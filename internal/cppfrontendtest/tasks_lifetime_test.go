package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func taskRuntimeProbe(t *testing.T) ([]byte, string) {
	t.Helper()
	m := taskSourceModule(t, `function Work(n:int64):int64{return n+1;}function result():int64{const t=startTask(Work,7);return taskJoin(t).value;}`)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range m.Functions {
		if f.Name == "Work" {
			return cpp, f.Symbol
		}
	}
	t.Fatal("missing worker")
	return nil, ""
}

func TestCPPFrontendTasksAutomaticJoin(t *testing.T) {
	cpp, _ := taskRuntimeProbe(t)
	cpp = append(cpp, []byte(`
#include <atomic>
#include <cstdio>
#include <thread>
static std::atomic<bool> gate{false};
static std::atomic<int> completed{0};
static std::int64_t probe(std::int64_t value) noexcept {
 while(!gate.load(std::memory_order_acquire))std::this_thread::yield();
 completed.fetch_add(1,std::memory_order_release);return value;
}
int main(){
 for(int i=0;i<64;++i){
  gate.store(false,std::memory_order_release);
  {
   auto a=kir_start_task(probe,std::int64_t(i));if(!a.valid())return 1;
   auto b=a;a={};if(!b.valid() || a.valid())return 2;
   gate.store(true,std::memory_order_release);
  }
  if(completed.load(std::memory_order_acquire)!=i+1)return 3;
 }
 std::puts("ok");
}
`)...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "ok\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind", "tsan"}, "-pthread")
	t.Log("64 copies/final-owner drops per executed mode: automatic completion without an explicit get, with atomic publication and no timing-dependent expected output")
}

func TestCPPFrontendTasksAllocationFailure(t *testing.T) {
	cpp, worker := taskRuntimeProbe(t)
	cpp = append(cpp, []byte(fmt.Sprintf(`
#include <atomic>
#include <cstdlib>
#include <cstdio>
static std::atomic<bool> fail_allocation{false};
void* operator new(std::size_t size){
 if(fail_allocation.load(std::memory_order_acquire))throw std::bad_alloc();
 if(void* p=std::malloc(size?size:1))return p;
 throw std::bad_alloc();
}
// @frees(p)
void operator delete(void* p) noexcept{std::free(p);}
// @frees(p)
void operator delete(void* p,std::size_t) noexcept{::operator delete(p);}
int main(){
 for(int i=0;i<128;++i){
  fail_allocation.store(true,std::memory_order_release);
  auto absent=kir_start_task(%s,std::int64_t(i));
  fail_allocation.store(false,std::memory_order_release);
  if(absent.valid())return 1;
 }
 std::puts("ok");
}
`, worker))...)
	checkNativeOwnerProgram(t, cpp)
	// Allocator interposition is separate from sanitizer/Memcheck workloads,
	// which exercise ordinary task creation and final-state cleanup above.
	checkMapNativeModes(t, cpp, "", "ok\n", []string{"O0", "O2", "gcc"}, "-pthread")
}
