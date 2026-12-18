package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func testTaskDataAllocation(t *testing.T) {
	m := standardTextModule(t, taskDataFiles(), "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		for i := 0; i < 11; i++ {
			for _, name := range []string{fmt.Sprintf("Rotate%d", i), fmt.Sprintf("Process%d", i)} {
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
[[gnu::noinline]] void* operator new(std::size_t size){if(void* p=std::malloc(size?size:1)){++allocations;return p;}throw std::bad_alloc();}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept{if(p){++releases;}std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept{if(p){++releases;}std::free(p);}
template<class F> struct Parameter;
template<class R,class A> struct Parameter<R(*)(A) noexcept>{using Type=A;};
int main(){
`)
	for i := 0; i < 11; i++ {
		for _, prefix := range []string{"Rotate", "Process"} {
			name := fmt.Sprintf("%s%d", prefix, i)
			symbol := symbols[name]
			if symbol == "" {
				t.Fatal("missing task payload function", name)
			}
			fmt.Fprintf(&h, `{const auto a=allocations,d=releases;{
 using P=typename Parameter<decltype(&%s)>::Type;struct Snapshot{bool F0;P F1;};
 std::promise<P> producer;auto ready=producer.get_future().share();producer.set_value(P{});
 const auto before=allocations,freed=releases;
 for(int i=0;i<128;++i){auto alias=ready;auto value=kir_join_task<Snapshot>(alias);if(!value.F0||!(value.F1==P{})){return 1;}}
 if(allocations!=before||releases!=freed){return 2;}
 }if(allocations-a!=releases-d){return 3;}}
`, symbol)
		}
	}
	h.WriteString("std::puts(\"ok\");}\n")
	// Precompleted states isolate value/handle copies from async thread startup.
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), "", "ok\n", []string{"O0", "O2", "gcc"}, "-pthread")
	t.Log("22 array/record payload types × 128 alias/get copies: no additional C++ new/delete activity after state setup; enclosing allocations balance")
}
