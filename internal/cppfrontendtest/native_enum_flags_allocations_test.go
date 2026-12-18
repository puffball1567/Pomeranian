package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendNativeEnumFlagsAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": enumFlagSource()}, "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("missing enum flag evaluator")
	}
	h := strings.ReplaceAll(`
#include <cstdlib>
#include <cstdio>
#include <new>
static std::size_t allocations=0,releases=0;
static constexpr bool check_counts=true;
[[gnu::noinline]] void* operator new(std::size_t n){if(void* p=std::malloc(n?n:1)){++allocations;return p;}throw std::bad_alloc();}
[[gnu::noinline]] void* operator new(std::size_t n,const std::nothrow_t&) noexcept {if(void* p=std::malloc(n?n:1)){++allocations;return p;}return nullptr;}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,const std::nothrow_t&) noexcept {if(p)++releases;std::free(p);}
static volatile std::uint64_t seed=0;
int main(){const auto a=allocations,f=releases;std::uint64_t sum=0;
for(std::uint64_t n=0;n<128;++n){seed=n*std::uint64_t{0x9e3779b97f4a7c15};const auto x=seed;
for(auto v:${Evaluate}(x,~x)){sum=sum*std::uint64_t{0x100000001b3}^v;}}
if(check_counts&&(allocations!=a||releases!=f))return 1;
std::printf("%llu\n",static_cast<unsigned long long>(sum));}
`, "${Evaluate}", symbol)
	var checksum uint64
	for n := uint64(0); n < 128; n++ {
		x := n * uint64(0x9e3779b97f4a7c15)
		for _, oracle := range enumFlagOracles {
			for _, v := range oracle(x, ^x) {
				checksum = checksum*uint64(0x100000001b3) ^ v
			}
		}
	}
	want := fmt.Sprintln(checksum)
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), h...)), "", want, []string{"O0", "O2", "gcc", "asan"}, "-Itestdata")
	// Valgrind interposes new/delete; retain the workload/checksum and full leak
	// checks independently of the ordinary allocation counters.
	memory := strings.Replace(h, "check_counts=true", "check_counts=false", 1)
	if memory == h {
		t.Fatal("missing counter mode")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), memory...)), "", want, []string{"valgrind"}, "-Itestdata")
	t.Logf("128 x eight profiles: zero algorithm allocations/releases, thirteen observed values per profile; handwritten Go checksum %d; independent full Valgrind passed", checksum)
}
