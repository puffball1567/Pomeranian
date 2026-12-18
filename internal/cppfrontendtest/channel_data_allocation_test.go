package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func testChannelDataAllocation(t *testing.T) {
	m := standardTextModule(t, channelDataFiles(), "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		for i := 0; i < 11; i++ {
			for _, prefix := range []string{"Array", "PacketValue"} {
				name := fmt.Sprintf("%s%d", prefix, i)
				if strings.HasSuffix(f.Name, "_"+name) {
					symbols[name] = f.Symbol
				}
			}
		}
	}
	var h strings.Builder
	h.WriteString(`
#include <cstdlib>
#include <cstdio>
static std::size_t allocations=0,releases=0;
static int fail_after=-1;
[[gnu::noinline]] void* operator new(std::size_t size){
 if(fail_after==0)throw std::bad_alloc();
 if(fail_after>0)--fail_after;
 if(void* p=std::malloc(size?size:1)){++allocations;return p;}throw std::bad_alloc();}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept{if(p){++releases;}std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept{if(p){++releases;}std::free(p);}
template<class F> struct Parameter;
template<class R,class A> struct Parameter<R(*)(A) noexcept>{using Type=A;};
int main(){
`)
	for i := 0; i < 11; i++ {
		for _, prefix := range []string{"Array", "PacketValue"} {
			name := fmt.Sprintf("%s%d", prefix, i)
			symbol := symbols[name]
			if symbol == "" {
				t.Fatal("missing payload function", name)
			}
			fmt.Fprintf(&h, `{using P=typename Parameter<decltype(&%s)>::Type;struct Snapshot{bool F0;P F1;};
 const auto a=allocations,d=releases;{
 auto channel=kir_channel_new<P>(3);if(!channel)return 1;auto alias=channel;
 const auto before=allocations,freed=releases;
 for(int i=0;i<128;++i){if(!kir_channel_send<P>(alias,P{}))return 2;
 auto result=kir_channel_receive<Snapshot>(channel);if(!result.F0||!(result.F1==P{}))return 3;}
 if(!kir_channel_close(alias)||kir_channel_receive<Snapshot>(alias).F0)return 4;
 if(allocations!=before||releases!=freed)return 5;
 }if(allocations-a!=releases-d)return 6;
 for(int attempt=0;attempt<8;++attempt){for(int stage=0;stage<2;++stage){
 const auto old=allocations,was=releases;fail_after=stage;auto empty=kir_channel_new<P>(3);fail_after=-1;
 if(empty||allocations-old!=releases-was)return 7;}}
}
`, symbol)
		}
	}
	h.WriteString("std::puts(\"ok\");}\n")
	// Allocator interposers replace the very operators counted/injected here.
	// Full Valgrind checks run on the independent matrix/lifetime workloads.
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), "", "ok\n", []string{"O0", "O2", "gcc"}, "-pthread")
	t.Log("22 array/record payload shapes × 128 queue round trips: no additional C++ new/delete after state setup; balanced final aliases and 8×2 construction-failure stages per shape")
}
