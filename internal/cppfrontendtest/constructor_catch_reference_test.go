package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

const constructorCatchCPPReference = `
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <string>
#include <utility>
namespace constructor_catch_reference {
using Word=std::uint64_t;
struct Error{std::int64_t value;};
static Word trace=0,calls=0;
static void mark(Word v){trace=trace*10+static_cast<std::uint8_t>(v);++calls;}
template<class F> struct Cleanup{F action;explicit Cleanup(F f):action(std::move(f)){}Cleanup(const Cleanup&)=delete;Cleanup(Cleanup&&)=delete;~Cleanup() noexcept{action();}};
template<class F> static Cleanup<F> on_exit(F f){return Cleanup<F>(std::move(f));}
static void raise(std::int64_t v){
 const auto local=std::make_unique<std::int64_t>(v);const auto guard=on_exit([v=static_cast<Word>(*local)+40]{mark(v);});
 if(v%3==0){mark(1);throw Error{v+7};}mark(2);
}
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
   const auto m=static_cast<std::int64_t>(n%97)-48;const Word bias=1+n%2;Word total=n+bias;
   const auto branch=on_exit([bias]{mark(100+bias);});
   try{
    const auto scoped=std::make_unique<std::int64_t>(m);const auto guard=on_exit([v=static_cast<Word>(*scoped)+10]{mark(v);});
    base+=bias;raise(m);total+=3;mark(3);if(m%5==0){throw Error{m-11};}
   }catch(Error caught){
    auto error=caught.value;const auto guard=on_exit([v=static_cast<Word>(error)+20]{mark(v);});
    ++error;total+=static_cast<Word>(error);mark(4);base+=2;
    try{
     const auto held=std::make_unique<std::int64_t>(error);const auto inner=on_exit([v=static_cast<Word>(*held)+30]{mark(v);});
     if(error%2==0){throw Error{error+9};}mark(5);
    }catch(Error inner){mark(static_cast<Word>(inner.value));total+=static_cast<Word>(inner.value);}
   }
   try{
    try{if(m%4==0){const auto guard=on_exit([]{mark(61);});throw Error{m-5};}mark(6);}
    catch(Error caught){auto first=caught.value;const auto guard=on_exit([]{mark(62);});first+=2;mark(static_cast<Word>(first));throw Error{first+1};}
    mark(7);
   }catch(Error caught){mark(static_cast<Word>(caught.value));total+=static_cast<Word>(caught.value);}
   int i=0;bool stop=false;
   while(i<4){
    const auto iteration=on_exit([v=static_cast<Word>(i)+70]{mark(v);});++i;
    try{
     const auto guard=on_exit([v=static_cast<Word>(i)+80]{mark(v);});
     switch(i){
      case 1:if(m%2==0){throw Error{m+3};}total+=5;break;
      case 2:if(m%3==1){continue;}total+=6;break;
      case 3:if(m%3==-1){stop=true;break;}total+=7;break;
      default:total+=8;
     }
     if(stop){break;}mark(8);
    }catch(Error code){const auto guard=on_exit([v=static_cast<Word>(code.value)+90]{mark(v);});total+=static_cast<Word>(code.value);if(i==1){continue;}}
    total+=10;
   }
   auto p=std::make_unique<Word>(total);Hooks::resource(p);
   const auto scalar=on_exit([v=*p]{mark(v);});total=*p;Hooks::take(std::move(p));
   x=total;y=x+base;text=std::string("caught\0\xff",8)+std::to_string(m);during=trace;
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

func TestCPPFrontendConstructorCatchReference(t *testing.T) {
	m := classStaticSetterModule(t, constructorCatchSource(true), true)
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
		for _, v := range handwrittenConstructorCatch(seed*classOperatorMix, ^seed, true) {
			hash = (hash ^ v) * 1099511628211
		}
	}
	driver := fmt.Sprintf(`%s
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);for(std::uint64_t seed=0;seed<1024;++seed){const auto n=seed*UINT64_C(11400714819323198485);const auto actual=%s(n,~seed);if(actual!=constructor_catch_reference::evaluate(n)){return 1;}for(auto v:actual){hash=(hash^v)*UINT64_C(1099511628211);}}if(hash!=UINT64_C(%d)){return 2;}std::cout<<"ok\n";}`, constructorCatchCPPReference, symbol, hash)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
	if !t.Failed() {
		t.Logf("1,024 complete evaluations / 10,240 values match handwritten C++ and Go checksum %d", hash)
	}
}
