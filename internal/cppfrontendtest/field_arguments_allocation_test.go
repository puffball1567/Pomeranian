package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func testFieldArgumentAllocation(t *testing.T) {
	source := `type R={left:Box<int64>,right:Box<int64>};function Fresh(n:int64):R{return {left:box(n),right:box(n+1)};}function Read(p:Box<int64>,n:int64):int64{return boxRead(p)+n;}function Add(p:Box<int64>,n:int64):void{boxWrite(p,boxRead(p)+n);}function Exercise(r:R,s:R):int64{for(let i=0;i<64;i++){Add(r.left,Read(s.right,1));}return boxRead(r.left);}function result():int64{return 0;}`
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
void* operator new(std::size_t size){if(void* p=std::malloc(size?size:1)){++allocations;return p;}throw std::bad_alloc();}
// @frees(p)
void operator delete(void* p) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
void operator delete(void* p,std::size_t) noexcept {::operator delete(p);}
int main(){for(std::int64_t i=0;i<128;++i){const auto initial=allocations,initialFreed=releases;
 {auto r=%s(i);auto s=%s(i);const auto before=allocations,freed=releases;
 if(%s(r,s)!=i+64*(i+2)){return 1;}
 if(allocations!=before||releases!=freed){return 2;}}
 if(allocations-initial!=releases-initialFreed)return 3;}
 std::puts("ok");}
`, symbols["Fresh"], symbols["Fresh"], symbols["Exercise"])
	// Interposition measures borrow staging independently of sanitizer runtimes.
	checkMapNativeModes(t, append(cpp, []byte(h)...), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 cycles per mode; 64 field-update calls per cycle add zero allocations/releases, then packet cleanup balances observed allocations")
}
