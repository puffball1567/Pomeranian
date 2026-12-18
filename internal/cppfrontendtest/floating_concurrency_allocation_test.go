package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func testFloatingConcurrencyAllocation(t *testing.T) {
	const cycle = `function Cycle$W(pipe:Channel<$F>,bits:$B):$B{let out:$B=0;for(let i=0;i<64;i++){const alias=pipe;if(!channelSend(alias,bitCast<$F>(bits))){return 0;}const r=channelReceive(alias);if(!r.ok){return 0;}out=bitCast<$B>(r.value);}return out;}`
	source := strings.NewReplacer("$W", "64", "$F", "float64", "$B", "uint64").Replace(cycle) + strings.NewReplacer("$W", "32", "$F", "float32", "$B", "uint32").Replace(cycle) + `function result():int64{return 0;}`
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
[[gnu::noinline]] void* operator new(std::size_t size){if(void* p=std::malloc(size?size:1)){++allocations;return p;}throw std::bad_alloc();}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept{if(p){++releases;}std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept{if(p){++releases;}std::free(p);}
int main(){for(std::uint64_t i=1;i<=128;++i){const auto a=allocations,d=releases;{
 auto wide=kir_channel_new<double>(1);auto narrow=kir_channel_new<float>(1);
 if(!wide||!narrow){return 1;}
 const auto before=allocations,freed=releases;
 const auto x=UINT64_C(0x7ff0000000000000)|i;const auto y=UINT32_C(0x7f800000)|static_cast<std::uint32_t>(i);
 if(%s(wide,x)!=x||%s(narrow,y)!=y){return 2;}
 if(allocations!=before||releases!=freed){return 3;}
 }if(allocations-a!=releases-d){return 4;}}
 std::puts("ok");}
`, symbols["Cycle64"], symbols["Cycle32"])
	// Allocator interposition runs separately from sanitizer/Memcheck workloads.
	checkMapNativeModes(t, append(cpp, []byte(h)...), "", "ok\n", []string{"O0", "O2", "gcc"}, "-pthread")
	t.Log("128 cycles × 64 messages × two widths: channel aliases/send/receive add no heap allocation/release after queue creation; enclosing allocations balance")
}
