package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

const scopedNamespaceAliasReference = `
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
namespace Library {
 namespace Numbers {
  using Word=std::uint64_t;
  static constexpr std::int64_t Width=2;
  static constexpr Word Bias=31;
  using Pair=std::array<Word,Width>;
  static constexpr Pair Data{20,22};
  struct Owned{std::unique_ptr<Word> value;Word code;};
  static Owned make(Word x){return {std::make_unique<Word>(x),x+Bias};}
  static Word read(const Owned& value){return *value.value+value.code;}
  static Word work(Word x,Word y){auto value=make(x);const auto before=read(value);value=make(y);return before+read(value);}
  static Word sum(Word x,Word y=Bias){return x+y;}
  template<class T> static T identity(T x){return x;}
 }
 namespace Narrow {static std::uint64_t value(std::uint64_t x){return std::uint64_t(static_cast<std::uint32_t>(x))+7;}}
}
namespace App {
 namespace Local=Library::Numbers;
 namespace N=Local;
 using Row=std::array<N::Word,N::Width>;
 static constexpr Row Copy=N::Data;
 static N::Word run(N::Word x,N::Word y=N::Bias){return N::sum(x,y);}
 static N::Word owner(N::Word x,N::Word y){return Local::work(x,y);}
 static N::Word callback(N::Word x){const auto fn=&N::identity<N::Word>;return fn(x);}
 namespace Inner {namespace N=Library::Narrow;static std::uint64_t value(std::uint64_t x){return N::value(x);}}
}
namespace Public=App;
namespace Root=Public::Local;
static std::array<std::uint64_t,10> reference(std::uint64_t x,std::uint64_t y){return {Public::run(x,y),Public::owner(x,y),Public::Inner::value(x),Public::Copy[0],Public::Copy[1],std::uint64_t(Public::N::Width),Root::sum(x),App::callback(y),Root::identity<Root::Word>(x),App::run(y)};}
`

func TestCPPFrontendScopedNamespaceAliasesReference(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": scopedNamespaceAliasSource}, "main.kirsrc", sourcecompiler.Options{})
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
		for _, v := range handwrittenScopedNamespaceAliases(seed*classOperatorMix, ^seed) {
			hash = (hash ^ v) * 1099511628211
		}
	}
	probe := fmt.Sprintf(`%s
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);for(std::uint64_t seed=0;seed<1024;++seed){const auto x=seed*UINT64_C(11400714819323198485),y=~seed;const auto actual=%s(x,y);if(actual!=reference(x,y))return 1;for(auto value:actual)hash=(hash^value)*UINT64_C(1099511628211);}if(hash!=UINT64_C(%d))return 2;std::cout<<"ok\n";}`, scopedNamespaceAliasReference, symbol, hash)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	t.Logf("1,024 evaluations / 10,240 full values match C++ scoped aliases and Go checksum %d", hash)
}
