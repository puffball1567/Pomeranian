package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

const nestedNamespacesReference = `
#include <array>
#include <memory>
#include <iostream>
namespace Tree {
 static std::uint64_t Step(std::uint64_t x){return x*UINT64_C(11400714819323198485)+7;}
 static std::uint64_t Root(std::uint64_t x){return x+31;}
 namespace Left {
  static std::uint64_t Step(std::uint64_t x){return x^UINT64_C(1609587929392839161);}
  namespace Deep {
   static std::uint64_t Mix(std::uint64_t x,std::uint64_t y){return Step(x)+Tree::Step(y)+Root(x);}
   static std::uint64_t Default(std::uint64_t x,std::uint64_t(*fn)(std::uint64_t)=Step){return fn(x);}
   static std::uint64_t Capture(std::uint64_t x){const auto fn=[bias=std::uint64_t(11)](std::uint64_t n){return Step(n)+Root(n)+bias;};return fn(x);}
   static std::uint64_t Shadow(std::uint64_t x){const auto Step=[](std::uint64_t n){return n+13;};const auto fn=[Step](std::uint64_t n){return Step(n);};return fn(x);}
   static std::uint64_t Work(std::uint64_t x,std::uint64_t y){auto value=std::make_unique<std::uint64_t>(x);const auto first=*value;value=std::make_unique<std::uint64_t>(y);return first+*value;}
   static std::uint64_t Sum(std::uint64_t n){if(n==0)return 0;return n+Sum(n-1);}
  }
 }
 namespace Right {static std::uint64_t Evaluate(std::uint64_t x,std::uint64_t y){return Left::Deep::Mix(x,y)^Step(y);}}
}
namespace Tree::Left::Deep {template<class T>static T Identity(T value){return value;}}
namespace Tree {namespace Left {static std::uint64_t Evaluate(std::uint64_t x,std::uint64_t y){return Deep::Mix(x,y);}}}
static std::array<std::uint64_t,11> reference(std::uint64_t x,std::uint64_t y){return {Tree::Step(x),Tree::Left::Step(x),Tree::Left::Deep::Mix(x,y),Tree::Right::Evaluate(x,y),Tree::Left::Evaluate(x,y),Tree::Left::Deep::Default(x),Tree::Left::Deep::Capture(x),Tree::Left::Deep::Shadow(x),Tree::Left::Deep::Identity(y),Tree::Left::Deep::Work(x,y),Tree::Left::Deep::Sum(x&15)};}
`

func TestCPPFrontendNestedNamespacesReference(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": nestedNamespacesSource}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var symbol string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing evaluator")
	}
	hash := uint64(1469598103934665603)
	for seed := uint64(0); seed < 1024; seed++ {
		for _, v := range handwrittenNestedNamespaces(seed*classOperatorMix, ^seed) {
			hash = (hash ^ v) * 1099511628211
		}
	}
	probe := fmt.Sprintf(`%s
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);for(std::uint64_t seed=0;seed<1024;++seed){const auto x=seed*UINT64_C(11400714819323198485),y=~seed;const auto actual=%s(x,y);if(actual!=reference(x,y))return 1;for(auto v:actual)hash=(hash^v)*UINT64_C(1099511628211);}if(hash!=UINT64_C(%d))return 2;std::cout<<"ok\n";}`, nestedNamespacesReference, symbol, hash)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	t.Logf("1,024 evaluations / 11,264 complete values match C++ namespaces and Go checksum %d", hash)
}
