package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOptionalOwnerMethodsAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": optionalOwnerScalarSource}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "Exercise" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing optional-owner evaluator")
	}
	want := uint64(1469598103934665603)
	for n := int64(0); n < 1024; n++ {
		for _, v := range handwrittenOptionalOwnerExercise(n) {
			want = (want ^ uint64(v)) * 1099511628211
		}
	}
	probe := fmt.Sprintf(`
#include <cstdlib>
#include <cstdio>
#include <new>
static std::size_t allocations=0,releases=0,peak=0;
static constexpr bool check_counts=true;
static void CountAllocation(){++allocations;const auto live=allocations-releases;if(live>peak)peak=live;}
[[gnu::noinline]] void* operator new(std::size_t n){if(void* p=std::malloc(n?n:1)){CountAllocation();return p;}throw std::bad_alloc();}
[[gnu::noinline]] void* operator new(std::size_t n,const std::nothrow_t&) noexcept{if(void* p=std::malloc(n?n:1)){CountAllocation();return p;}return nullptr;}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept{if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept{if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,const std::nothrow_t&) noexcept{if(p)++releases;std::free(p);}
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);
 for(std::int64_t n=0;n<1024;++n){volatile std::int64_t seed=n;const auto before=allocations,freed=releases;peak=allocations-releases;
 for(auto v:%s(seed)){hash=(hash^static_cast<std::uint64_t>(v))*UINT64_C(1099511628211);}
 if(check_counts&&(allocations-before>195||allocations-before!=releases-freed||peak>(before-freed)+3)){return 1;}}
 if(hash!=UINT64_C(%d)){return 2;}std::puts("ok");}
`, symbol, want)
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan"})
	probe = strings.Replace(probe, "check_counts=true", "check_counts=false", 1)
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), probe...)), "", "ok\n", []string{"valgrind"})
	t.Logf("1,024 evaluations × 192 optional and one retaining method calls = 197,632 calls; 4,096 values; Go checksum %d; at most 195 payload allocations/evaluation, three simultaneously live payloads and balanced releases; elision allowed", want)
}
