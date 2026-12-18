package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendSharedBoxesAllocation(t *testing.T) {
	m := sharedSourceModule(t, `function Create(n:int64):SharedBox<int64>{return sharedBox(n);}function Copy(p:SharedBox<int64>):SharedBox<int64>{return p;}function Watch(p:SharedBox<int64>):WeakBox<int64>{return weakBox(p);}function Read(p:WeakBox<int64>):boolean{return weakRead(p).ok;}function result():int64{return 0;}`)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	cpp = append(cpp, []byte(fmt.Sprintf(`
#include <cstdlib>
#include <cstdio>
static bool fail_allocation=false;
static std::size_t allocations=0, releases=0;
void* operator new(std::size_t size) {
  if(fail_allocation) throw std::bad_alloc();
  if(void* p=std::malloc(size?size:1)){++allocations;return p;}
  throw std::bad_alloc();
}
// @frees(p)
void operator delete(void* p) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
void operator delete(void* p,std::size_t) noexcept {::operator delete(p);}
int main(){
 for(int i=0;i<128;++i){
  const auto before=allocations, freed=releases;
  auto a=%s(7);
  if(!a)return 1;
  auto w=%s(a);
  auto b=%s(a);
  if(allocations!=before+1 || !%s(w))return 2;
  a={};
  if(!%s(w))return 3;
  b={};
  if(%s(w))return 4;
  if(releases!=freed)return 5;
  w={};
  if(releases!=freed+1)return 6;
  fail_allocation=true;
  auto absent=%s(9);
  fail_allocation=false;
  if(absent || allocations!=before+1 || releases!=freed+1)return 7;
 }
 std::puts("ok");
}
`, symbols["Create"], symbols["Watch"], symbols["Copy"], symbols["Read"], symbols["Read"], symbols["Read"], symbols["Create"]))...)
	checkNativeOwnerProgram(t, cpp)
	// Sanitizers/Memcheck interpose allocators themselves. Their ordinary shared
	// allocation/release paths are covered by differential and integration tests.
	checkMapNativeModes(t, cpp, "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 cycles per native mode: one control-block allocation, allocation-free copies/weak observers, last-weak cleanup and handled allocation failure")
}
