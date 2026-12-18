package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendNativeNestedClassesNativeReference(t *testing.T) {
	raw, err := generateCPPImport(t, nativeNestedSource, sourcecompiler.Options{Emit: "kir", CPPBindings: nativeNestedCatalog(t)})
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
		for _, value := range handwrittenNativeNested(seed) {
			hash = (hash ^ value) * 1099511628211
		}
	}
	reference := `
#include <iostream>
using NativeEntry=vault_api::Item;
// @moves(input)
static std::uint64_t reference_forward(NativeEntry input) noexcept{return NativeEntry::take(std::move(input));}
static std::array<std::uint64_t,15> reference(std::uint64_t seed){
 native_vault::reset();std::array<std::uint64_t,15> out{};
 {NativeEntry a(seed);out[0]=a.read();a.set(seed^UINT64_C(11400714819323198485));auto b=NativeEntry::make(seed+1);const auto c=a.clone();
 out[1]=a.read();out[2]=b.read();out[3]=c.read();out[9]=a.same(a);out[10]=a.same(c);
 a.set(seed+2);const vault_api::Token token(seed^UINT64_C(3735928559));out[4]=a.read();out[5]=c.read();out[6]=reference_forward(std::move(b));out[7]=token.read();out[8]=static_cast<std::uint8_t>(NativeEntry::State::Ready);}
 out[11]=native_vault::live_count();out[12]=native_vault::created_count();out[13]=native_vault::released_count();out[14]=native_vault::move_count();return out;}
`
	var actual []string
	for _, field := range []struct {
		name string
		n    int
	}{{"values", 9}, {"identity", 2}, {"state", 4}} {
		for i := 0; i < field.n; i++ {
			actual = append(actual, fmt.Sprintf("static_cast<std::uint64_t>(r.%s[%d])", collectionResultSlot(t, fn.Result, field.name), i))
		}
	}
	probe := fmt.Sprintf(`
%s
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);
 for(std::uint64_t seed=0;seed<1024;++seed){const auto expected=reference(seed);const auto r=%s(seed);const auto actual=std::array<std::uint64_t,15>{%s};
 if(actual!=expected||actual[14]!=2){return 1;}
 for(std::size_t i=0;i<14;++i){hash=(hash^actual.at(i))*UINT64_C(1099511628211);}}
 if(hash!=UINT64_C(%d)){return 2;}std::cout<<"ok\n";}
`, reference, fn.Symbol, strings.Join(actual, ","), hash)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-I"+nativeNestedDirectory)
	t.Logf("1,024 evaluations / 14,336 Go-modeled payload/identity/lifetime values; handwritten C++ full values and two native moves agree; Go checksum %d", hash)
}
