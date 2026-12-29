package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const nativeOperatorsReference = `
#include <array>
#include <iostream>
// Preserve the language's by-value consuming receiver boundary.
// @moves(n)
static std::uint64_t consume_operator(const native_operators::Number n){return std::move(n).operator~();}
// @moves(n)
static std::uint64_t finish_operator(native_operators::Number n){return consume_operator(std::move(n));}
static std::array<std::uint64_t,15> reference(std::uint64_t x,std::uint64_t y){
 using native_operators::Number;native_operators::reset();std::array<std::uint64_t,15> r{};
 // Name the borrowed operand through the member call so the checker
 // can resolve the same operator declaration and its argument contract.
 {Number a(x);const Number b(y);Number sum=a.operator+(b);const Number neg=-a;
 r[0]=sum.read();r[1]=a+std::uint64_t(7);r[2]=neg.read();r[3]=a(9);r[4]=a[2];r[5]=a.operator==(b);r[6]=static_cast<bool>(a);
 r[7]=a++;++a;a+=3;r[8]=a.read();r[9]=finish_operator(std::move(sum));r[10]=a.operator()<std::uint64_t>(10,11);}
 r[11]=native_operators::live_count();r[12]=native_operators::created_count();r[13]=native_operators::released_count();r[14]=native_operators::move_count();return r;
}
`

func TestCPPFrontendNativeOperatorReference(t *testing.T) {
	raw, err := generateCPPImport(t, nativeOperatorPrefix+nativeOperatorWork, sourcecompiler.Options{Emit: "kir", CPPBindings: nativeOperatorCatalog(t)})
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
	}{{"values", 11}, {"state", 4}} {
		for i := 0; i < field.n; i++ {
			values = append(values, fmt.Sprintf("r.%s[%d]", collectionResultSlot(t, fn.Result, field.name), i))
		}
	}
	hash := uint64(1469598103934665603)
	for seed := uint64(0); seed < 1024; seed++ {
		v := append(handwrittenNativeOperators(seed*classOperatorMix, ^seed), 2)
		for _, x := range v {
			hash = (hash ^ x) * 1099511628211
		}
	}
	probe := fmt.Sprintf(`%s
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);for(std::uint64_t seed=0;seed<1024;++seed){const auto x=seed*UINT64_C(11400714819323198485),y=~seed;const auto r=%s(x,y);const auto actual=std::array<std::uint64_t,15>{%s};if(actual!=reference(x,y))return 1;for(auto v:actual)hash=(hash^v)*UINT64_C(1099511628211);}if(hash!=UINT64_C(%d))return 2;std::cout<<"ok\n";}`, nativeOperatorsReference, fn.Symbol, strings.Join(values, ","), hash)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-I"+nativeOperatorDirectory)
	t.Logf("1,024 evaluations / 15,360 complete payload, lifetime and move values match native C++ operators and Go checksum %d", hash)
}
func TestCPPFrontendNativeOperatorCompositions(t *testing.T) {
	catalog := nativeOperatorCatalog(t)
	for _, s := range []string{
		`function result():int64{let a=Create(uint64(1));Add(a,Create(uint64(2)));return int64(Read(a)+uint64(41));}`,
		`function result():int64{return int64(Read(Add(Create(uint64(20)),Create(uint64(22)))));}`,
		`function result():int64{let a=Create(uint64(1));a=Add(a,Create(uint64(41)));return int64(Read(a));}`,
		`function result():int64{let a=Create(uint64(39));if(Valid(a)){AddAssign(a,uint64(3));}return int64(Call(a,uint64(0)));}`,
	} {
		raw, err := generateCPPImport(t, nativeOperatorPrefix+s, sourcecompiler.Options{Emit: "cpp", Executable: true, CPPBindings: catalog})
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, enumMapKeyChecked(raw), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-I"+nativeOperatorDirectory)
	}
}
