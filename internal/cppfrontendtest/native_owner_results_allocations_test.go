package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendNativeOwnerResultElision(t *testing.T) {
	const source = `import cpp {Make_int64 as Make,Clone_int64 as Clone,Read_int64 as Read,Reset,Live,Created,Released,Moves} from "results";
 function Values(seed:uint64):[3]int64{const a=Make(int64(seed));const b=Clone(a);const c=Clone(Make(int64(seed+uint64(1))));return [Read(a),Read(b),Read(c)];}
 function Evaluate(seed:uint64):{values:[3]int64,state:[4]uint64}{Reset();const v=Values(seed);return {values:v,state:[Live(),Created(),Released(),Moves()]};}function result():int64{return 42;}`
	raw, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", CPPBindings: nativeOwnerResultCatalog(t)})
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
		if f.Name == "Evaluate" {
			fn = f
		}
	}
	if fn.Symbol == "" {
		t.Fatal("missing evaluator")
	}
	hash := uint64(1469598103934665603)
	for seed := uint64(0); seed < 1024; seed++ {
		for _, v := range []uint64{seed, seed, seed + 1, 0, 4, 4, 0} {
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
static std::array<std::uint64_t,7> reference(std::int64_t seed){
 native_results::reset();std::array<std::uint64_t,7> out{};
 {const auto a=native_results::make<std::int64_t>(seed);const auto b=a.clone();const auto c=native_results::make<std::int64_t>(seed+1).clone();
 out[0]=static_cast<std::uint64_t>(a.read());out[1]=static_cast<std::uint64_t>(b.read());out[2]=static_cast<std::uint64_t>(c.read());}
 out[3]=native_results::live_count();out[4]=native_results::created_count();out[5]=native_results::released_count();out[6]=native_results::moves;return out;}
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);
 for(std::uint64_t seed=0;seed<1024;++seed){const auto before=allocations;const auto expected=reference(static_cast<std::int64_t>(seed));const auto r=%s(seed);
 const auto actual=std::array<std::uint64_t,7>{static_cast<std::uint64_t>(r.%s[0]),static_cast<std::uint64_t>(r.%s[1]),static_cast<std::uint64_t>(r.%s[2]),r.%s[0],r.%s[1],r.%s[2],r.%s[3]};
 if(actual!=expected||allocations!=before){return 1;}
 for(auto v:actual){hash=(hash^v)*UINT64_C(1099511628211);}}
 if(hash!=UINT64_C(%d)){return 2;}
 std::puts("ok");}
`, fn.Symbol, collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "state"), collectionResultSlot(t, fn.Result, "state"), collectionResultSlot(t, fn.Result, "state"), collectionResultSlot(t, fn.Result, "state"), hash)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
	t.Logf("1,024 evaluations / 7,168 complete values; handwritten C++ and Go checksum %d; zero operator-new calls and zero native moves in either result-elision path", hash)
}
