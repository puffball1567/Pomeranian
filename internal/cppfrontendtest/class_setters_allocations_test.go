package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const classSetterScalarSource = `class Scalar{state:int64;get value():int64{return this.state;}set value(v:int64){this.state=v;}Read():int64{return this.state;}}
function ScalarRun(seed:int64):[5]int64{let p=new Scalar(seed);const old=p;const bound=p.Read;p.value=seed+1;const first=p.value;p["value"]=seed+2;return [old.value,first,p.value,bound(),old.value];}
function result():int64{return 0;}`

func TestCPPFrontendClassSetterAllocations(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": classSetterScalarSource}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "ScalarRun" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing scalar setter evaluator")
	}
	want := uint64(1469598103934665603)
	for n := int64(0); n < 1024; n++ {
		for _, v := range []int64{n, n + 1, n + 2, n, n} {
			want = (want ^ uint64(v)) * 1099511628211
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
[[gnu::noinline]] void operator delete(void* p) noexcept{if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept{if(p)++releases;std::free(p);}
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);
 for(std::int64_t n=0;n<1024;++n){volatile std::int64_t seed=n;const auto before=allocations,freed=releases;
  for(auto value:%s(seed)){hash=(hash^static_cast<std::uint64_t>(value))*UINT64_C(1099511628211);}
  if(check_counts&&(allocations!=before||releases!=freed)){return 1;}
 }
 if(hash!=UINT64_C(%d)){return 2;}std::puts("ok");}
`, symbol, want)
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan"})
	vg := strings.Replace(probe, "check_counts=true", "check_counts=false", 1)
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), vg...)), "", "ok\n", []string{"valgrind"})
	t.Logf("1,024 scalar setter evaluations: 5,120 values, Go checksum %d, zero evaluation allocations/releases including bound receiver snapshots", want)
}
