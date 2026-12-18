package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const nativeWordOperatorsReference = `
#include <array>
#include <iostream>
struct NativeWord {
 std::uint64_t value;
 explicit NativeWord(std::uint64_t x) noexcept:value(x){}
 NativeWord operator+(NativeWord b)const noexcept{return NativeWord(value+b.value);}
 NativeWord operator+(std::uint64_t b)const noexcept{return NativeWord(value+b);}
 NativeWord operator+()const noexcept{return NativeWord(value);}
 NativeWord operator-(NativeWord b)const noexcept{return NativeWord(value-b.value);}
 NativeWord operator-()const noexcept{return NativeWord(0-value);}
 NativeWord operator*(NativeWord b)const noexcept{return NativeWord(value*b.value);}
 NativeWord operator/(NativeWord b)const noexcept{return NativeWord(value/(b.value|1));}
 NativeWord operator%(NativeWord b)const noexcept{return NativeWord(value%(b.value|1));}
 NativeWord operator&(NativeWord b)const noexcept{return NativeWord(value&b.value);}
 NativeWord operator|(NativeWord b)const noexcept{return NativeWord(value|b.value);}
 NativeWord operator^(NativeWord b)const noexcept{return NativeWord(value^b.value);}
 NativeWord operator<<(std::uint64_t b)const noexcept{return NativeWord(value<<(b&63));}
 NativeWord operator>>(std::uint64_t b)const noexcept{return NativeWord(value>>(b&63));}
 NativeWord operator~()const noexcept{return NativeWord(~value);}
 bool operator!()const noexcept{return value==0;}
 bool operator==(NativeWord b)const noexcept{return (value&255)==(b.value&255);}
 bool operator<(NativeWord b)const noexcept{return value<b.value;}
 bool operator<=(NativeWord b)const noexcept{return value<=b.value;}
 bool operator>(NativeWord b)const noexcept{return value>b.value;}
 bool operator>=(NativeWord b)const noexcept{return value>=b.value;}
};
static std::array<std::uint64_t,22> reference(std::uint64_t x,std::uint64_t y){const NativeWord a(x),b(y);return {(a+b).value,(a+UINT64_C(7)).value,(a-b).value,(a*b).value,(a/b).value,(a%b).value,(a&b).value,(a|b).value,(a^b).value,(-a).value,(+a).value,(~a).value,(a<<y).value^(a>>y).value,!a,a==b,a!=b,a<b,a<=b,a>b,a>=b,a==a,NativeWord(x+256)==a};}
`

func TestCPPFrontendClassOperatorNativeReference(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": classOperatorsDefinition + classOperatorsEvaluation}, "main.kirsrc", sourcecompiler.Options{})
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
	probe := fmt.Sprintf(`%s
int main() {
  for (std::uint64_t seed = 0; seed < 1024; ++seed) {
    const auto x = seed * UINT64_C(11400714819323198485), y = ~seed;
    const auto r = %s(x, y);
    if (std::array<std::uint64_t, 22>{%s} != reference(x, y)) return 1;
  }
  std::cout << "ok\n";
}`, nativeWordOperatorsReference, fn.Symbol, classOperatorObservations(t, fn))
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	t.Logf("1,024 evaluations / 22,528 values and flags per mode match handwritten C++ operators")
}

func classOperatorObservations(t *testing.T, fn kir.Function) string {
	t.Helper()
	var values []string
	for _, field := range []struct {
		name string
		n    int
	}{{"values", 13}, {"flags", 9}} {
		for i := 0; i < field.n; i++ {
			values = append(values, fmt.Sprintf("static_cast<std::uint64_t>(r.%s[%d])", collectionResultSlot(t, fn.Result, field.name), i))
		}
	}
	return strings.Join(values, ",")
}

const classOperatorMix uint64 = 11400714819323198485
