package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const namespaceDeclarationsReference = `
#include <array>
#include <memory>
#include <iostream>
static std::uint64_t Global(std::uint64_t x){return x+31;}
namespace Alt{static std::uint64_t Step(std::uint64_t x){return x^UINT64_C(1609587929392839161);}}
namespace Calc{
 static std::uint64_t Step(std::uint64_t x){return x*UINT64_C(11400714819323198485)+7;}
 static std::uint64_t Mix(std::uint64_t x,std::uint64_t y){return Step(x)^Alt::Step(y);}
 static std::uint64_t Default(std::uint64_t x,std::uint64_t(*fn)(std::uint64_t)=Step){return fn(x);}
 static std::uint64_t Captured(std::uint64_t x){const auto fn=[bias=std::uint64_t(11)](std::uint64_t n){return Step(n)+bias;};return fn(x);}
 static std::uint64_t Shadow(std::uint64_t x){const auto Step=[](std::uint64_t n){return n+13;};const auto fn=[Step](std::uint64_t n){return Step(n);};return fn(x);}
 static std::uint64_t ParamShadow(std::uint64_t x,std::uint64_t(*Step)(std::uint64_t)){return Step(x);}
 static std::uint64_t Outer(std::uint64_t x){return Global(x);}
}
namespace Calc{
 template<class T> static T Identity(T v){return v;}
 static std::uint64_t Sum(std::uint64_t n){if(n==0)return 0;return n+Sum(n-1);}
}
namespace Storage{
 static std::uint64_t Work(std::uint64_t x){auto value=std::make_unique<std::uint64_t>(x);const auto first=*value;value=std::make_unique<std::uint64_t>(x+3);return first+*value;}
}
static std::array<std::uint64_t,15> reference(std::uint64_t x,std::uint64_t y){return {Calc::Step(x),Alt::Step(y),Calc::Mix(x,y),Calc::Default(x),Calc::Captured(x),Calc::Shadow(x),Calc::ParamShadow(x,Alt::Step),Calc::Identity(y),Calc::Sum(x&15),Storage::Work(x),x+99,Calc::Outer(x),Calc::Step(x)==Calc::Step(x),Calc::Step(x)==Alt::Step(x),Alt::Step(x)==Alt::Step(x)};}
`

func TestCPPFrontendNamespaceReference(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": namespaceDeclarationsSource}, "main.kirsrc", sourcecompiler.Options{})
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
	}{{"values", 12}, {"flags", 3}} {
		for i := 0; i < field.n; i++ {
			values = append(values, fmt.Sprintf("static_cast<std::uint64_t>(r.%s[%d])", collectionResultSlot(t, fn.Result, field.name), i))
		}
	}
	hash := uint64(1469598103934665603)
	for seed := uint64(0); seed < 1024; seed++ {
		for _, v := range handwrittenNamespaceDeclarations(seed*classOperatorMix, ^seed) {
			hash = (hash ^ v) * 1099511628211
		}
	}
	probe := fmt.Sprintf(`%s
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);for(std::uint64_t seed=0;seed<1024;++seed){const auto x=seed*UINT64_C(11400714819323198485),y=~seed;const auto r=%s(x,y);const auto actual=std::array<std::uint64_t,15>{%s};if(actual!=reference(x,y))return 1;for(auto v:actual)hash=(hash^v)*UINT64_C(1099511628211);}if(hash!=UINT64_C(%d))return 2;std::cout<<"ok\n";}`, namespaceDeclarationsReference, fn.Symbol, strings.Join(values, ","), hash)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	t.Logf("1,024 evaluations / 15,360 complete values and comparison flags match C++ namespaces and Go checksum %d", hash)
}
