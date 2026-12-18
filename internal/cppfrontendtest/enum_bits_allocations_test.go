package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendEnumBitsAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": enumBitSource()}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing enum bit evaluator")
	}
	want := uint64(1469598103934665603)
	for n := uint64(0); n < 128; n++ {
		x := n * uint64(0x9e3779b97f4a7c15)
		y := ^x
		for _, oracle := range enumBitOracles {
			for _, v := range oracle(x, y) {
				want = (want ^ v) * 1099511628211
			}
		}
	}
	probe := fmt.Sprintf(`
#include <cstdlib>
#include <cstdio>
#include <new>
static std::size_t allocations=0,releases=0;
static constexpr bool check_counts=true;
[[gnu::noinline]] void* operator new(std::size_t n){if(void* p=std::malloc(n?n:1)){++allocations;return p;}throw std::bad_alloc();}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept {if(p)++releases;std::free(p);}
int main(){std::uint64_t checksum=UINT64_C(1469598103934665603);
 for(std::uint64_t n=0;n<128;++n){
  volatile std::uint64_t x=n*UINT64_C(0x9e3779b97f4a7c15),y=~x;
  const auto before=allocations,freed=releases;
  for(auto value:%s(x,y)){checksum=(checksum^value)*UINT64_C(1099511628211);}
  if(check_counts&&(allocations!=before||releases!=freed)){return 1;}
 }
 if(checksum!=UINT64_C(%d)){return 2;}
 std::puts("ok");}
`, symbol, want)
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan"}, "-Itestdata")
	memory := strings.Replace(probe, "check_counts=true", "check_counts=false", 1)
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), memory...)), "", "ok\n", []string{"valgrind"}, "-Itestdata")
	t.Logf("128 evaluations, eight enum types, 24 observations each: no evaluation allocation/release; handwritten Go checksum %d", want)
}
