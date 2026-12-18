package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendNativeConsumingArgumentCosts(t *testing.T) {
	raw, err := generateCPPImport(t, nativeConsumingSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: nativeConsumingCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(raw)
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
		t.Fatal("missing evaluator")
	}
	hash := uint64(1469598103934665603)
	for seed := uint64(0); seed < 1024; seed++ {
		for _, v := range []uint64{seed, 0, seed, ^uint64(0), 1, seed, 0, seed, ^uint64(0), 1, 0, 12, 12} {
			hash = (hash ^ v) * 1099511628211
		}
	}
	probe := fmt.Sprintf(`
#include <cstdlib>
#include <cstdio>
#include <new>
#ifndef HAKURYU_MEASURE_NATIVE_ALLOCATIONS
#define HAKURYU_MEASURE_NATIVE_ALLOCATIONS 1
#endif
static std::size_t allocations=0;
[[gnu::noinline]] void* operator new(std::size_t n){if(void* p=std::malloc(n?n:1)){++allocations;return p;}throw std::bad_alloc();}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept{std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept{std::free(p);}
using Owner=native_consume::Owner<std::int64_t>;
// @moves(input)
static Owner reference_forward(Owner input) noexcept{return native_consume::relay_value(std::move(input));}
static std::array<std::uint64_t,14> reference(std::int64_t seed){
 native_consume::reset();std::array<std::uint64_t,14> out{};
 {
 auto a=native_consume::make(seed);out[0]=static_cast<std::uint64_t>(native_consume::take_value(std::move(a)));
 auto b=native_consume::make<std::int64_t>(0);out[1]=static_cast<std::uint64_t>(native_consume::take_rvalue(std::move(b)));
 auto c=native_consume::make(seed);out[2]=static_cast<std::uint64_t>(native_consume::take_const_rvalue(std::move(c)));
 auto d=native_consume::make<std::int64_t>(-1);const auto e=reference_forward(std::move(d));out[3]=static_cast<std::uint64_t>(e.read());
 auto f=native_consume::make<std::int64_t>(1);const auto g=native_consume::relay_rvalue(std::move(f));out[4]=static_cast<std::uint64_t>(g.read());
 auto h=native_consume::make(seed);const auto i=native_consume::from_const_rvalue(std::move(h));out[5]=static_cast<std::uint64_t>(i.read());
 auto j=native_consume::make<std::int64_t>(0);native_consume::Slot<std::int64_t> slot(std::move(j));out[6]=static_cast<std::uint64_t>(slot.read());
 auto k=native_consume::make(seed);out[7]=static_cast<std::uint64_t>(slot.take_value(std::move(k)));
 auto l=native_consume::make<std::int64_t>(-1);const auto m=slot.receive(std::move(l));out[8]=static_cast<std::uint64_t>(m.read());
 auto n=native_consume::make<std::int64_t>(1);out[9]=static_cast<std::uint64_t>(slot.inspect(std::move(n)));
 auto o=native_consume::make(seed);native_consume::sink(std::move(o));
 }
 out[10]=native_consume::live_count();out[11]=native_consume::created_count();out[12]=native_consume::released_count();out[13]=native_consume::move_count();return out;}
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);
 for(std::uint64_t seed=0;seed<1024;++seed){const auto before=allocations;const auto expected=reference(static_cast<std::int64_t>(seed));const auto reference_allocations=allocations-before;const auto r=%s(seed);const auto source_allocations=allocations-before-reference_allocations;
 const auto actual=std::array<std::uint64_t,14>{static_cast<std::uint64_t>(r.%s[0]),static_cast<std::uint64_t>(r.%s[1]),static_cast<std::uint64_t>(r.%s[2]),static_cast<std::uint64_t>(r.%s[3]),static_cast<std::uint64_t>(r.%s[4]),static_cast<std::uint64_t>(r.%s[5]),static_cast<std::uint64_t>(r.%s[6]),static_cast<std::uint64_t>(r.%s[7]),static_cast<std::uint64_t>(r.%s[8]),static_cast<std::uint64_t>(r.%s[9]),r.%s[0],r.%s[1],r.%s[2],r.%s[3]};
 if(HAKURYU_MEASURE_NATIVE_ALLOCATIONS && (reference_allocations!=12||source_allocations!=reference_allocations)){return 1;}
 if(actual[13]!=10||expected[13]!=10){return 4;}
 for(std::size_t j=0;j<13;++j){if(actual[j]!=expected[j]){return 2;}hash=(hash^actual[j])*UINT64_C(1099511628211);}}
 if(hash!=UINT64_C(%d)){return 3;}
 std::puts("ok");}
`, fn.Symbol, collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "state"), collectionResultSlot(t, fn.Result, "state"), collectionResultSlot(t, fn.Result, "state"), collectionResultSlot(t, fn.Result, "state"), hash)
	code := enumMapKeyChecked(append(cpp, probe...))
	checkMapNativeModes(t, code, "", "ok\n", []string{"O0", "O2", "gcc", "asan"}, "-Itestdata", "-fno-builtin")
	// Valgrind replaces operator new, so the application counter cannot measure
	// its allocations. Keep value/move assertions and every runtime memory check.
	checkMapNativeModes(t, code, "", "ok\n", []string{"valgrind"}, "-Itestdata", "-DHAKURYU_MEASURE_NATIVE_ALLOCATIONS=0")
	t.Logf("1,024 evaluations / 13,312 payload/lifetime values match handwritten C++ and Go checksum %d; O0/O2/GCC/ASan measure twelve payload allocations in both paths and no adapter heap allocations; all five modes preserve source 10 / direct C++ 10 moves", hash)
}
