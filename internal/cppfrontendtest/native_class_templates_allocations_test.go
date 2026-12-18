package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendNativeClassTemplateAllocations(t *testing.T) {
	data, err := generateCPPImport(t, nativeClassTemplateSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: nativeClassTemplateCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var f kir.Function
	for _, x := range m.Functions {
		if x.Name == "Evaluate_int64" {
			f = x
		}
	}
	if f.Symbol == "" {
		t.Fatal("missing scalar evaluator")
	}
	hash := uint64(1469598103934665603)
	for i := uint64(0); i < 1024; i++ {
		for _, v := range []uint64{i, 0, 0, i, 9223372036854775807, 0, 1, 1} {
			hash = (hash ^ v) * 1099511628211
		}
	}
	probe := fmt.Sprintf(`
#include <cstdlib>
#include <cstdio>
#include <new>
static std::size_t allocations=0;
[[gnu::noinline]] void* operator new(std::size_t n){if(void* p=std::malloc(n?n:1)){++allocations;return p;}throw std::bad_alloc();}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept{std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept{std::free(p);}
static std::array<std::uint64_t,8> reference(std::int64_t seed){
 class_templates::reset();std::array<std::uint64_t,8> out{};
 {class_templates::Cell<std::int64_t,UINT64_MAX,false,INT64_MIN> cell(seed);
 out[0]=static_cast<std::uint64_t>(cell.read());cell.write(0);out[1]=static_cast<std::uint64_t>(cell.read());
 out[2]=static_cast<std::uint64_t>(cell.exchange(seed));auto moved=std::move(cell);out[3]=static_cast<std::uint64_t>(moved.read());out[4]=moved.tag();}
 out[5]=class_templates::live_count();out[6]=class_templates::created_count();out[7]=class_templates::released_count();return out;}
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);
 for(std::uint64_t seed=0;seed<1024;++seed){const auto before=allocations;const auto expected=reference(static_cast<std::int64_t>(seed));const auto r=%s(seed);
 const auto actual=std::array<std::uint64_t,8>{static_cast<std::uint64_t>(r.%s[0]),static_cast<std::uint64_t>(r.%s[1]),static_cast<std::uint64_t>(r.%s[2]),static_cast<std::uint64_t>(r.%s[3]),r.%s,r.%s[0],r.%s[1],r.%s[2]};
 if(actual!=expected||allocations!=before){return 1;}
 for(auto v:actual)hash=(hash^v)*UINT64_C(1099511628211);}
 if(hash!=UINT64_C(%d)){return 2;}
 std::puts("ok");}
`, f.Symbol, collectionResultSlot(t, f.Result, "values"), collectionResultSlot(t, f.Result, "values"), collectionResultSlot(t, f.Result, "values"), collectionResultSlot(t, f.Result, "values"), collectionResultSlot(t, f.Result, "tag"), collectionResultSlot(t, f.Result, "state"), collectionResultSlot(t, f.Result, "state"), collectionResultSlot(t, f.Result, "state"), hash)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
	t.Logf("1,024 evaluations; 8,192 values match handwritten C++ class-template operations and Go checksum %d; zero operator-new calls for source and C++ baseline", hash)
}
