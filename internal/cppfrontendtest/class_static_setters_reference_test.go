package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

const classStaticSetterCPPReference = `
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <string>
namespace static_reference {
using Word=std::uint64_t;
using Fn=Word(*)(Word);
static Word trace=0,calls=0;
static void step(std::uint8_t v){trace=trace*10+v;++calls;}
static Word rhs(Word v){step(2);return v;}
static bool flag(bool v){step(2);return v;}
static Word plus(Word v){step(13);return v+3;}
static Fn action(){step(2);return plus;}
static std::string text(std::string v){step(2);return v;}
struct Record{Word value;std::string text;};
struct Access {
 static Word value(){step(1);return 31;}
 static void value(Word v){step(3);step(static_cast<std::uint8_t>(v));}
 static bool flag(){step(4);return false;}
 static void flag(bool v){step(5);step(v?6:7);}
 static Fn action(){step(8);return nullptr;}
 static void action(Fn v){step(9);step(static_cast<std::uint8_t>(v(10)));}
 static Fn present(){step(22);return plus;}
 static void present(Fn){step(23);}
 // @borrows(v)
 static void resource(std::unique_ptr<Word>& v){step(11);*v+=1;step(static_cast<std::uint8_t>(*v));}
 static void take(std::unique_ptr<Word> v){step(12);step(static_cast<std::uint8_t>(*v));}
 static double number(){step(17);return 20.0;}
 static void number(double v){step(18);step(static_cast<std::uint8_t>(v));}
 static std::string text(){step(19);return std::string("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\0\xff",64);}
 static void text(std::string v){step(20);step(static_cast<std::uint8_t>(v.size()));}
 static void record(Record v){step(21);step(static_cast<std::uint8_t>(v.value));step(static_cast<std::uint8_t>(v.text.size()));}
 static void early(Word v){step(14);if(v>0)return;step(15);}
 static void twice(Word v){value(v);value(v+1);}
};
static std::array<Word,13> evaluate(Word x,Word y){
 trace=0;calls=0;Access::value(rhs(x));const auto a=trace;
 {const auto before=Access::value();const auto operand=rhs(y);Access::value(before+operand);}const auto b=trace;
 Access::value(Access::value()+1);const auto c=trace;
 if(!Access::flag()){Access::flag(flag(true));}const auto d=trace;
 if(Access::flag()){Access::flag(flag(true));}const auto e=trace;
 if(Access::action()==nullptr){Access::action(action());}if(Access::present()==nullptr){Access::present(action());}const auto f=trace;
 auto p=std::make_unique<Word>(x);Access::resource(p);const auto g=trace;
 Access::take(std::make_unique<Word>(y));Access::number(Access::number()+22.0);{const auto before=Access::text();const auto operand=text(std::to_string(x));Access::text(before+operand);}Access::record(Record{y,std::to_string(x)});const auto h=trace;
 for(int i=0;i<2;++i){Access::value(Access::value()+1);}const auto j=trace;
 Access::early(x);const auto k=trace;Access::twice(y);const auto l=trace;
 return {a,b,c,d,e,f,g,h,j,k,l,*p,calls};
}
}
`

const classStaticSetterPureCPPReference = `
#include <array>
#include <bit>
#include <cstdint>
#include <iostream>
#include <memory>
namespace pure_static_reference {
using Word=std::uint64_t;
struct Signal{static Word value(){return 31;}static void value(Word v){throw std::bit_cast<std::int64_t>(v);}
// @borrows(v)
static void resource(std::unique_ptr<Word>& v){*v+=1;}
};
static Word observe(Word v){try{Signal::value(v);}catch(std::int64_t error){return static_cast<Word>(error);}return 0;}
static std::array<Word,8> evaluate(Word x,Word y){const auto shift=y%130;auto p=std::make_unique<Word>(x);Signal::resource(p);return {observe(x),observe(Signal::value()+y),observe(Signal::value()-y),observe(Signal::value()*y),observe(shift<64?Signal::value()<<shift:0),observe(shift<64?Signal::value()>>shift:0),observe(Signal::value()-1),*p};}
}
`

func TestCPPFrontendClassStaticSetterReference(t *testing.T) {
	for _, c := range []struct {
		name, source, reference, call string
		native                        bool
		oracle                        func(uint64, uint64) []uint64
	}{
		{"effects", classStaticSetterSource, classStaticSetterCPPReference, "static_reference::evaluate", true, func(x, y uint64) []uint64 { r := handwrittenClassStaticSetters(x, y); return r[:] }},
		{"errors", classStaticSetterPureSource, classStaticSetterPureCPPReference, "pure_static_reference::evaluate", false, func(x, y uint64) []uint64 { r := handwrittenClassStaticSetterPure(x, y); return r[:] }},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := classStaticSetterModule(t, c.source, c.native)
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
				for _, v := range c.oracle(seed*classOperatorMix, ^seed) {
					hash = (hash ^ v) * 1099511628211
				}
			}
			probe := fmt.Sprintf(`%s
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);for(std::uint64_t seed=0;seed<1024;++seed){const auto x=seed*UINT64_C(11400714819323198485),y=~seed;const auto actual=%s(x,y);if(actual!=%s(x,y))return 1;for(auto v:actual)hash=(hash^v)*UINT64_C(1099511628211);}if(hash!=UINT64_C(%d))return 2;std::cout<<"ok\n";}`, c.reference, symbol, c.call, hash)
			var flags []string
			if c.native {
				flags = []string{"-Itestdata"}
			}
			checkMapNativeModes(t, enumMapKeyChecked(append(cpp, probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, flags...)
			if t.Failed() {
				return
			}
			t.Logf("1,024 evaluations / %d complete values match handwritten C++ and Go checksum %d", 1024*len(c.oracle(0, 0)), hash)
		})
	}
}
