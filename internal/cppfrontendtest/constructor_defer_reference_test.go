package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

const constructorDeferCPPReference = `
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <string>
#include <utility>
namespace constructor_defer_reference {
using Word=std::uint64_t;
static Word trace=0,calls=0;
static void mark(Word v){trace=trace*10+static_cast<std::uint8_t>(v);++calls;}
static Word next(Word v){mark(v+100);return v+1;}
static void finish(Word v=next(17)){mark(v);}
static void text_finish(const std::string& v){mark(static_cast<Word>(v.size())+30);}
template<class F> struct Cleanup {
 F action;
 explicit Cleanup(F f):action(std::move(f)){}
 Cleanup(const Cleanup&)=delete;Cleanup(Cleanup&&)=delete;
 ~Cleanup() noexcept{action();}
};
template<class F> static Cleanup<F> on_exit(F f){return Cleanup<F>(std::move(f));}
struct Hooks {
 // @borrows(v)
 static void resource(std::unique_ptr<Word>& v){mark(50);*v+=1;mark(*v);}
 // @moves(owned)
 static void take(std::unique_ptr<Word> owned){mark(51);mark(*owned);}
};
struct Flow {
 Word base=7,x=0,y=0,during=0;std::string text;
 explicit Flow(Word n){
  const auto root=on_exit([]{finish(90);});
  if(n%2==0){
   const auto a=on_exit([v=next(n)]{finish(v);});
   const auto b=on_exit([]{finish(91);});
   const auto c=on_exit([]{finish();});
   auto label=std::string("even\0\xff",6)+std::to_string(n);
   const auto d=on_exit([label]{text_finish(label);});label+="changed";
   auto p=std::make_unique<Word>(n);Hooks::resource(p);
   const auto e=on_exit([v=*p]{finish(v);});x=*p;Hooks::take(std::move(p));
   y=x+base;text=label;
   int i=0;while(i<3){
    const auto iteration=on_exit([v=static_cast<Word>(i)+20]{finish(v);});
    ++i;if(i==2){continue;}if(i==3){break;}mark(static_cast<Word>(i)+40);
   }
   during=trace;
  }else{
   switch(n%3){
    case 0:{
     const auto a=on_exit([v=next(n)]{finish(v);});const auto b=on_exit([]{finish(92);});
     y=n+5;x=y+base;text="zero"+std::to_string(n);during=trace;
    }[[fallthrough]];
    case 1:{const auto a=on_exit([]{finish(93);});x=n+2;y=x+base;text="one"+std::to_string(n);during=trace;}break;
    default:{const auto a=on_exit([]{finish(94);});x=n-1;y=x+base;text="other"+std::to_string(n);during=trace;}
   }
  }
  mark(80);
 }
 Word total(Word extra=2) const{return base+x+y+static_cast<Word>(text.size())+extra;}
};
static std::array<Word,10> evaluate(Word n){
 trace=0;calls=0;Flow value(n);const Flow saved=value;
 const auto bound=[saved](Word extra){return saved.total(extra);};value.x+=1;value.text+="!";
 return {value.base,value.x,value.y,static_cast<Word>(value.text.size()),static_cast<Word>(saved.text.size()),value.during,saved.total(2),bound(2),trace,calls};
}
}
// @koichiro
// @spatial
// @initcheck
`

func TestCPPFrontendConstructorDeferReference(t *testing.T) {
	m := classStaticSetterModule(t, constructorDeferSource(true), true)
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
		for _, v := range handwrittenConstructorDefer(seed*classOperatorMix, ^seed, true) {
			hash = (hash ^ v) * 1099511628211
		}
	}
	driver := fmt.Sprintf(`%s
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);for(std::uint64_t seed=0;seed<1024;++seed){const auto n=seed*UINT64_C(11400714819323198485);const auto actual=%s(n,~seed);if(actual!=constructor_defer_reference::evaluate(n))return 1;for(auto v:actual){hash=(hash^v)*UINT64_C(1099511628211);}}if(hash!=UINT64_C(%d))return 2;std::cout<<"ok\n";}`, constructorDeferCPPReference, symbol, hash)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
	if !t.Failed() {
		t.Logf("1,024 complete evaluations / 10,240 values match handwritten C++ and Go checksum %d", hash)
	}
}
