package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

const constructorStaticCPPReference = `
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <string>
namespace constructor_static_reference {
using Word=std::uint64_t;
static Word trace=0,calls=0;
static void step(std::uint8_t v){trace=trace*10+v;++calls;}
static Word rhs(Word v){step(2);return v;}
static bool flag(bool v){step(2);return v;}
struct Hooks {
 static Word value(){step(1);return 31;}
 static void value(Word v){step(3);step(static_cast<std::uint8_t>(v));}
 static bool flag(){step(4);return false;}
 static void flag(bool v){step(5);step(v?6:7);}
 static std::string text(){step(8);return std::string("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\0\xff",64);}
 static void text(const std::string& v){step(9);step(static_cast<std::uint8_t>(v.size()));}
 // @borrows(v)
 static void resource(std::unique_ptr<Word>& v){step(10);*v+=1;step(static_cast<std::uint8_t>(*v));}
 // @moves(owned)
 static void take(std::unique_ptr<Word> owned){step(11);step(static_cast<std::uint8_t>(*owned));}
};
struct Flow {
 Word base=7,x=0,y=0;std::string text;
 explicit Flow(Word n){
  if(n%2==0){
   Hooks::value(rhs(n));x=n+base;
   int i=0;
   while(i<3){
    ++i;if(i==2){continue;}
    const auto before=Hooks::value();const auto operand=rhs(static_cast<Word>(i));Hooks::value(before+operand);
    if(!Hooks::flag()){Hooks::flag(flag(true));}
   }
   auto owned=std::make_unique<Word>(n);Hooks::resource(owned);y=x+*owned;Hooks::take(std::move(owned));
   text=Hooks::text()+std::to_string(n);Hooks::text(text);
  }else{
   if(Hooks::flag()){Hooks::flag(flag(true));}
   switch(n%3){
    case 0:{Hooks::value(Hooks::value()+1);y=n+5;x=y+base;text=std::string("zero\0\xff",6)+std::to_string(n);Hooks::text(text);break;}
    case 1:{base+=2;Hooks::value(rhs(base));x=n+base;y=x+2;text="one"+std::to_string(n);Hooks::text(text);break;}
    default:{const auto before=Hooks::value();const auto operand=rhs(n);Hooks::value(before-operand);x=n-2;y=x+base;text="other"+std::to_string(n);Hooks::text(text);break;}
   }
  }
  Hooks::value(Hooks::value()+x);
 }
 Word total(Word extra=2) const{return base+x+y+static_cast<Word>(text.size())+extra;}
};
static std::array<Word,9> evaluate(Word n){
 trace=0;calls=0;Flow value(n);const Flow snapshot=value;
 const auto bound=[snapshot](Word extra){return snapshot.total(extra);};
 value.x+=1;value.text+="!";
 return {value.base,value.x,value.y,static_cast<Word>(value.text.size()),static_cast<Word>(snapshot.text.size()),snapshot.total(2),bound(2),trace,calls};
}
}
`

func TestCPPFrontendConstructorStaticReference(t *testing.T) {
	m := classStaticSetterModule(t, constructorStaticSource(true), true)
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
		for _, v := range handwrittenConstructorStatic(seed*classOperatorMix, ^seed) {
			hash = (hash ^ v) * 1099511628211
		}
	}
	driver := fmt.Sprintf(`%s
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);for(std::uint64_t seed=0;seed<1024;++seed){const auto n=seed*UINT64_C(11400714819323198485);const auto actual=%s(n,~seed);if(actual!=constructor_static_reference::evaluate(n))return 1;for(auto v:actual)hash=(hash^v)*UINT64_C(1099511628211);}if(hash!=UINT64_C(%d))return 2;std::cout<<"ok\n";}`, constructorStaticCPPReference, symbol, hash)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
	if !t.Failed() {
		t.Logf("1,024 complete evaluations / 9,216 values match handwritten C++ and Go checksum %d", hash)
	}
}
