package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func testFloatingOwnerAllocation(t *testing.T) {
	const exercise = `function Exercise$W(p:Box<$F>,s:SharedBox<$F>,bits:$B):[3]uint64{
 let observed:uint64=0;let shared:uint64=0;let pooled:uint64=0;
 for(let i=0;i<64;i++){
  boxWrite(p,bitCast<$F>(bits));{const view=boxRef(p);observed=uint64(bitCast<$B>(refRead(view).value));}
  const alias=s;const weak=weakBox(alias);shared=uint64(bitCast<$B>(weakRead(weak).value));
  const checked=boxReadChecked(tryBox(bitCast<$F>(bits)));pooled=uint64(bitCast<$B>(checked.value));
 }return [observed,shared,pooled];}`
	source := strings.NewReplacer("$W", "64", "$F", "float64", "$B", "uint64").Replace(exercise) + strings.NewReplacer("$W", "32", "$F", "float32", "$B", "uint32").Replace(exercise) + `function result():int64{return 0;}`
	capacity := uint32(1)
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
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
[[gnu::noinline]] void* operator new(std::size_t size,const std::nothrow_t&) noexcept {if(void* p=std::malloc(size?size:1)){++allocations;return p;}return nullptr;}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,const std::nothrow_t&) noexcept {if(p)++releases;std::free(p);}
int main(){for(std::uint64_t i=1;i<=128;++i){const auto a=allocations,d=releases;{
 const auto wide=UINT64_C(0x7ff0000000000000)|i;const auto narrow=UINT32_C(0x7f800000)|static_cast<std::uint32_t>(i);
 auto p=kir_owned_scalar<double>(std::bit_cast<double>(wide));auto s=kir_make_shared<double>(std::bit_cast<double>(wide));
 auto q=kir_owned_scalar<float>(std::bit_cast<float>(narrow));auto t=kir_make_shared<float>(std::bit_cast<float>(narrow));
 const auto before=allocations,freed=releases;const auto x=%s(p,s,wide);const auto y=%s(q,t,narrow);
 for(auto v:x){if(v!=wide){return 1;}}
 for(auto v:y){if(v!=narrow){return 2;}}
 if(allocations!=before||releases!=freed){return 3;}
 for(const auto& slot:kir_box_slots){if(slot.occupied.load()){return 4;}}
 }if(allocations-a!=releases-d)return 5;}std::puts("ok");}
`, symbols["Exercise64"], symbols["Exercise32"])
	// Keep allocator interposition separate from sanitizer and Memcheck programs.
	checkMapNativeModes(t, append(cpp, []byte(h)...), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 cycles × 64 iterations × two float widths: existing owners, Ref reads, shared/weak copies and bounded reuse perform no additional allocation/release; enclosing owner allocations balance")
}
