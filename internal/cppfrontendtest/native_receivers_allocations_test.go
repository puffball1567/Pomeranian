package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendNativeReceiverAllocations(t *testing.T) {
	data, err := generateCPPImport(t, nativeReceiverSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: nativeReceiverCatalog(t)})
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
	var fn kir.Function
	for _, f := range m.Functions {
		if f.Name == "Evaluate_int64" {
			fn = f
		}
	}
	if fn.Symbol == "" {
		t.Fatal("missing scalar evaluator")
	}
	hash := uint64(1469598103934665603)
	for seed := uint64(0); seed < 1024; seed++ {
		for _, v := range []uint64{seed, 0, 0, seed, 1, 2, 3, 4, 0, 4, 4} {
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
static std::array<std::uint64_t,11> reference(std::int64_t seed){
 native_receivers::reset();std::array<std::uint64_t,11> out{};
 {using Owner=native_receivers::Owner<std::int64_t>;Owner a(seed);
 out[0]=static_cast<std::uint64_t>(a.read());out[4]=std::as_const(a).select();out[5]=a.select();
 a.replace(0);out[1]=static_cast<std::uint64_t>(a.read());out[2]=static_cast<std::uint64_t>(std::move(a).finish());
 const Owner b(seed);out[3]=static_cast<std::uint64_t>(std::move(b).finish());
 Owner c(-1);out[6]=std::move(c).select();const Owner d(1);out[7]=std::move(d).select();}
 out[8]=native_receivers::live_count();out[9]=native_receivers::created_count();out[10]=native_receivers::released_count();return out;}
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);
 for(std::uint64_t seed=0;seed<1024;++seed){const auto before=allocations;const auto expected=reference(static_cast<std::int64_t>(seed));const auto r=%s(seed);
 const auto actual=std::array<std::uint64_t,11>{static_cast<std::uint64_t>(r.%s[0]),static_cast<std::uint64_t>(r.%s[1]),static_cast<std::uint64_t>(r.%s[2]),static_cast<std::uint64_t>(r.%s[3]),r.%s[0],r.%s[1],r.%s[2],r.%s[3],r.%s[0],r.%s[1],r.%s[2]};
 if(actual!=expected||allocations!=before){return 1;}
 for(auto v:actual){hash=(hash^v)*UINT64_C(1099511628211);}}
 if(hash!=UINT64_C(%d)){return 2;}
 std::puts("ok");}
`, fn.Symbol, collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "tags"), collectionResultSlot(t, fn.Result, "tags"), collectionResultSlot(t, fn.Result, "tags"), collectionResultSlot(t, fn.Result, "tags"), collectionResultSlot(t, fn.Result, "state"), collectionResultSlot(t, fn.Result, "state"), collectionResultSlot(t, fn.Result, "state"), hash)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
	t.Logf("1,024 evaluations / 11,264 complete values; handwritten C++ operations and Go checksum %d; zero operator-new calls in either path", hash)
}
