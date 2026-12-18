package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

const namespaceDataReference = `
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
namespace Config {
 using Word=std::uint64_t;
 static constexpr std::int64_t Width=2;
 using Pair=std::array<Word,Width>;
 static constexpr Pair Data{20,22};
 struct Point{std::uint64_t Word;std::uint64_t Width;};
 static constexpr Point Default{20,22};
 static constexpr Word Bias=31;
 struct Owned{std::unique_ptr<Word> value;Word code;};
 static Owned Make(Word x){return {std::make_unique<Word>(x),x+Bias};}
 static Word Read(const Owned& value){return *value.value+value.code;}
 static Word OwnerWork(Word x,Word y){auto value=Make(x);const auto before=Read(value);value=Make(y);return before+Read(value);}
 static Word Sum(Word x,Word y=Bias){const Pair copy=Data;return x+y+Bias+copy[0]+copy[1];}
 static Word Shadow(Word x){const Word Bias=x+11;const auto fn=[Bias](Word n){return n+Bias;};return fn(x);}
 static Word Local(Word x){using Small=std::int16_t;const Small value=static_cast<Small>(x);return static_cast<Word>(value);}
 namespace Inner{using Word=std::uint32_t;static constexpr Word Bias=7;static std::uint64_t Calculate(std::uint64_t x){const Word narrowed=static_cast<Word>(x);return std::uint64_t(narrowed)+std::uint64_t(Bias);}}
}
namespace Alias=Config;
using Outside=std::array<Alias::Word,Alias::Width>;
static constexpr Outside OutsideData=Alias::Data;
static std::array<std::uint64_t,13> reference(std::uint64_t x,std::uint64_t y){const Alias::Point point=Alias::Default;const Config::Pair copy=OutsideData;return {Alias::Sum(x,y),Config::OwnerWork(x,y),Alias::Shadow(x),Config::Inner::Calculate(x),Alias::Data[0],Alias::Data[1],point.Word,point.Width,std::uint64_t(Alias::Width),Alias::Bias,Config::Local(x),copy[0]+copy[1],Alias::Sum(x)};}
`

func TestCPPFrontendNamespaceDataReference(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": namespaceDataSource}, "main.kirsrc", sourcecompiler.Options{})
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
		for _, v := range handwrittenNamespaceData(seed*classOperatorMix, ^seed) {
			hash = (hash ^ v) * 1099511628211
		}
	}
	probe := fmt.Sprintf(`%s
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);for(std::uint64_t seed=0;seed<1024;++seed){const auto x=seed*UINT64_C(11400714819323198485),y=~seed;const auto actual=%s(x,y);if(actual!=reference(x,y))return 1;for(auto value:actual)hash=(hash^value)*UINT64_C(1099511628211);}if(hash!=UINT64_C(%d))return 2;std::cout<<"ok\n";}`, namespaceDataReference, symbol, hash)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	t.Logf("1,024 evaluations / 13,312 complete values match C++ namespace data and Go checksum %d", hash)
}
