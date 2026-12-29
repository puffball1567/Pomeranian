package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const nativeFreeOperatorsReference = `
#include <array>
#include <iostream>
static std::array<std::uint64_t,17> reference(std::uint64_t x,std::uint64_t y){
 using free_ops::Number;free_ops::reset();std::array<std::uint64_t,17> r{};
 // Qualified calls expose the operator parameter positions to Koichiro.
 {Number a(x);const Number b(y);const Number sum=free_ops::operator+(a,b);const Number left=free_ops::operator+(std::uint64_t(7),a);const Number neg=free_ops::operator-(a);
 r[0]=sum.read();r[1]=free_ops::operator+(a,std::uint64_t(9));r[2]=left.read();r[3]=neg.read();r[4]=free_ops::operator==(a,b);r[5]=free_ops::operator!(a);r[6]=::operator<(a,b);
 free_ops::operator+=(a,3);r[7]=a.read();Number c(x^UINT64_C(11400714819323198485)),d(y+11);Number taken=free_ops::operator^(std::move(c),std::move(d));const Number relay=free_ops::operator~(std::move(taken));r[8]=relay.read();r[9]=b.read();
 r[10]=free_ops::operator||(a,free_ops::tick(y));r[11]=free_ops::operator==(b,b);}
 r[12]=free_ops::live_count();r[13]=free_ops::created_count();r[14]=free_ops::released_count();r[15]=free_ops::move_count();r[16]=free_ops::tick_count();return r;
}
`

func TestCPPFrontendNativeFreeOperatorReference(t *testing.T) {
	raw, err := generateCPPImport(t, nativeFreeOperatorPrefix+nativeFreeOperatorWork, sourcecompiler.Options{Emit: "kir", CPPBindings: nativeFreeOperatorCatalog(t)})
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
	var values []string
	for _, field := range []struct {
		name string
		n    int
	}{{"values", 12}, {"state", 5}} {
		for i := 0; i < field.n; i++ {
			values = append(values, fmt.Sprintf("r.%s[%d]", collectionResultSlot(t, fn.Result, field.name), i))
		}
	}
	hash := uint64(1469598103934665603)
	for seed := uint64(0); seed < 1024; seed++ {
		for _, v := range handwrittenNativeFreeOperators(seed*classOperatorMix, ^seed) {
			hash = (hash ^ v) * 1099511628211
		}
	}
	probe := fmt.Sprintf(`%s
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);for(std::uint64_t seed=0;seed<1024;++seed){const auto x=seed*UINT64_C(11400714819323198485),y=~seed;const auto r=%s(x,y);const auto actual=std::array<std::uint64_t,17>{%s};if(actual!=reference(x,y))return 1;for(auto v:actual)hash=(hash^v)*UINT64_C(1099511628211);}if(hash!=UINT64_C(%d))return 2;std::cout<<"ok\n";}`, nativeFreeOperatorsReference, fn.Symbol, strings.Join(values, ","), hash)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-I"+nativeFreeOperatorDirectory)
	t.Logf("1,024 evaluations / 17,408 complete values match handwritten C++ free operators and Go checksum %d, including native moves, cleanup and eager RHS evaluation", hash)
}
