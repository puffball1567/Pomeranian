package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendNativeObjectArgumentAllocations(t *testing.T) {
	raw, err := generateCPPImport(t, nativeObjectArgumentSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: nativeObjectArgumentCatalog(t)})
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
	var f kir.Function
	for _, fn := range m.Functions {
		if fn.Name == "Evaluate_int64" {
			f = fn
		}
	}
	if f.Symbol == "" {
		t.Fatal("missing evaluator")
	}
	hash := uint64(1469598103934665603)
	for seed := uint64(0); seed < 1024; seed++ {
		for _, v := range []uint64{seed, 0, seed, seed, ^uint64(0), 1, ^uint64(0), ^uint64(0), ^uint64(0), 1, 0, 1, 0, 0, 5, 5, 0} {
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
static std::array<std::uint64_t,17> reference(std::int64_t seed){
 native_args::reset();std::array<std::uint64_t,17> out{};
 {auto a=native_args::make(seed);auto b=native_args::make<std::int64_t>(0);
 out[0]=static_cast<std::uint64_t>(native_args::read(a));out[1]=static_cast<std::uint64_t>(native_args::read(b));
 native_args::write(b,seed);out[2]=static_cast<std::uint64_t>(native_args::read(b));a.merge(b);out[3]=static_cast<std::uint64_t>(native_args::read(a));
 native_args::write<std::int64_t>(b,-1);native_args::copy(a,b);out[4]=static_cast<std::uint64_t>(native_args::read(a));a.assign(b);
 const native_args::Snapshot<std::int64_t> snapshot(a);native_args::write<std::int64_t>(a,1);out[5]=static_cast<std::uint64_t>(native_args::read(a));snapshot.restore(a);out[6]=static_cast<std::uint64_t>(native_args::read(a));
 const auto c=native_args::clone(a);const auto d=a.clone_other(b);out[7]=static_cast<std::uint64_t>(native_args::read(c));out[8]=static_cast<std::uint64_t>(native_args::read(d));
 out[9]=native_args::same(a,a);out[10]=native_args::same(a,b);out[11]=a.same(a);out[12]=a.same(c);}
 out[13]=native_args::live_count();out[14]=native_args::created_count();out[15]=native_args::released_count();out[16]=native_args::move_count();return out;}
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);
 for(std::uint64_t seed=0;seed<1024;++seed){const auto before=allocations;const auto expected=reference(static_cast<std::int64_t>(seed));const auto r=%s(seed);
 const auto actual=std::array<std::uint64_t,17>{static_cast<std::uint64_t>(r.%s[0]),static_cast<std::uint64_t>(r.%s[1]),static_cast<std::uint64_t>(r.%s[2]),static_cast<std::uint64_t>(r.%s[3]),static_cast<std::uint64_t>(r.%s[4]),static_cast<std::uint64_t>(r.%s[5]),static_cast<std::uint64_t>(r.%s[6]),static_cast<std::uint64_t>(r.%s[7]),static_cast<std::uint64_t>(r.%s[8]),static_cast<std::uint64_t>(r.%s[0]),static_cast<std::uint64_t>(r.%s[1]),static_cast<std::uint64_t>(r.%s[2]),static_cast<std::uint64_t>(r.%s[3]),r.%s[0],r.%s[1],r.%s[2],r.%s[3]};
 if(actual!=expected||allocations!=before){return 1;}
 for(auto v:actual){hash=(hash^v)*UINT64_C(1099511628211);}}
 if(hash!=UINT64_C(%d)){return 2;}
 std::puts("ok");}
`, f.Symbol, collectionResultSlot(t, f.Result, "values"), collectionResultSlot(t, f.Result, "values"), collectionResultSlot(t, f.Result, "values"), collectionResultSlot(t, f.Result, "values"), collectionResultSlot(t, f.Result, "values"), collectionResultSlot(t, f.Result, "values"), collectionResultSlot(t, f.Result, "values"), collectionResultSlot(t, f.Result, "values"), collectionResultSlot(t, f.Result, "values"), collectionResultSlot(t, f.Result, "identity"), collectionResultSlot(t, f.Result, "identity"), collectionResultSlot(t, f.Result, "identity"), collectionResultSlot(t, f.Result, "identity"), collectionResultSlot(t, f.Result, "state"), collectionResultSlot(t, f.Result, "state"), collectionResultSlot(t, f.Result, "state"), collectionResultSlot(t, f.Result, "state"), hash)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
	t.Logf("1,024 evaluations / 17,408 complete values; handwritten C++ and Go checksum %d; zero operator-new calls and zero native moves in either path", hash)
}
