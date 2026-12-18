package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

const constructorSwitchEffectsCPPReference = `
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <string>
#include <utility>
namespace constructor_switch_effects_reference {
using Word=std::uint64_t;
static Word trace=0,calls=0;
static void mark(Word v){trace=trace*10+static_cast<std::uint8_t>(v);++calls;}
static Word next(Word v){mark(v+100);return v+1;}
template<class F> struct Cleanup{F action;explicit Cleanup(F f):action(std::move(f)){}Cleanup(const Cleanup&)=delete;Cleanup(Cleanup&&)=delete;~Cleanup() noexcept{action();}};
template<class F> static Cleanup<F> on_exit(F f){return Cleanup<F>(std::move(f));}
struct Hooks{
 // @borrows(v)
 static void resource(std::unique_ptr<Word>& v){mark(50);*v+=1;mark(*v);}
 // @moves(owned)
 static void take(std::unique_ptr<Word> owned){mark(51);mark(*owned);}
};
struct Flow{
 Word base=7,x=0,y=0,during=0;std::string text;
 explicit Flow(Word n){
  const auto root=on_exit([]{mark(99);});
  {
   const Word bias=1+n%2;Word total=n+bias;base+=bias;
   const auto branch=on_exit([bias]{mark(90+bias);});
   switch(next(n%3)){
    case 1:{const auto guard=on_exit([]{mark(10);});total+=3;base+=1;}[[fallthrough]];
    case 2:{const auto guard=on_exit([]{mark(11);});total+=5;}break;
    default:{const auto guard=on_exit([]{mark(12);});total+=7;}
   }
   int i=0;bool stop=false;
   while(i<4){
    const auto iteration=on_exit([v=static_cast<Word>(i)+20]{mark(v);});++i;
    switch(i){
     case 1:
      switch(n%3){case 0:{const auto guard=on_exit([]{mark(30);});base+=2;total+=2;}break;default:{const auto guard=on_exit([]{mark(31);});total+=3;}}
      break;
     case 2:{const auto guard=on_exit([]{mark(32);});total+=4;if(n%3==0){continue;}}break;
     case 3:
      for(int j=0;j<3;++j){
       const auto inner=on_exit([v=static_cast<Word>(j)+40]{mark(v);});
       switch(j){case 0:total+=5;break;case 1:if(n%3==1){stop=true;break;}total+=6;continue;default:total+=7;}
       if(stop){break;}total+=8;
      }
      break;
     default:total+=9;
    }
    if(stop){break;}total+=10;if(i==4){break;}
   }
   switch(n%3){case 0:base+=10;break;case 1:total+=11;}
   auto p=std::make_unique<Word>(total);Hooks::resource(p);
   const auto scalar=on_exit([v=*p]{mark(v);});total=*p;Hooks::take(std::move(p));
   x=total;y=x+base;text=std::string("value\0\xff",7)+std::to_string(n);during=trace;
  }
  mark(80);
 }
 Word total(Word extra=2)const{return base+x+y+static_cast<Word>(text.size())+extra;}
};
static std::array<Word,10> evaluate(Word n){
 trace=0;calls=0;Flow value(n);const Flow saved=value;const auto bound=[saved](Word extra){return saved.total(extra);};value.x+=1;value.text+="!";
 return {value.base,value.x,value.y,static_cast<Word>(value.text.size()),static_cast<Word>(saved.text.size()),value.during,saved.total(2),bound(2),trace,calls};
}
}
`

func TestCPPFrontendConstructorSwitchEffectsReference(t *testing.T) {
	m := classStaticSetterModule(t, constructorSwitchEffectsSource(true), true)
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
		for _, v := range handwrittenConstructorSwitchEffects(seed*classOperatorMix, ^seed, true) {
			hash = (hash ^ v) * 1099511628211
		}
	}
	driver := fmt.Sprintf(`%s
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);for(std::uint64_t seed=0;seed<1024;++seed){const auto n=seed*UINT64_C(11400714819323198485);const auto actual=%s(n,~seed);if(actual!=constructor_switch_effects_reference::evaluate(n)){return 1;}for(auto v:actual){hash=(hash^v)*UINT64_C(1099511628211);}}if(hash!=UINT64_C(%d)){return 2;}std::cout<<"ok\n";}`, constructorSwitchEffectsCPPReference, symbol, hash)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
	if !t.Failed() {
		t.Logf("1,024 complete evaluations / 10,240 values match handwritten C++ and Go checksum %d", hash)
	}
}
