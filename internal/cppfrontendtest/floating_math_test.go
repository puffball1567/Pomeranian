package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"math/rand"
	"strings"
	"testing"
)

const floatingMathSource = `
function Math64(a:float64,b:float64):[13]float64 {
 return [abs(a),floor(a),ceil(a),trunc(a),round(a),min(a),max(a),min(a,b),max(a,b),min(b,a),max(b,a),min(a,b,-0.0,0.0),max(a,b,-0.0,0.0)];
}
function Math32(a:float32,b:float32):[13]float32 {
 return [abs(a),floor(a),ceil(a),trunc(a),round(a),min(a),max(a),min(a,b),max(a,b),min(b,a),max(b,a),min(a,b,-0.0,0.0),max(a,b,-0.0,0.0)];
}
type Small=float32;
function Compose(value:Small):Small {
 const convert=(x:Small):Small=>floor(abs(x));
 const values=map([value,value],convert);return max(values[0],values[1]);
}
function Context():float32 {
 const a:float32=min(1,0.25);const b=min(2.0,a,3);return max(a,b);
}
function Tick(count:Box<int64>,tag:int64):float64 {
 boxWrite(count,boxRead(count)*11+tag);
 return tag==1?bitCast<float64>(uint64(9221120237041090560)):float64(tag);
}
function Once():int64 {
 let count:Box<int64>=box(0);
 const low=min(Tick(count,1),Tick(count,2),Tick(count,3));
 const high=max(Tick(count,4),Tick(count,5));
 const a=abs(Tick(count,6));const b=floor(Tick(count,7));const c=ceil(Tick(count,8));
 const d=trunc(Tick(count,9));const e=round(Tick(count,10));
 return boxRead(count)*100+tryInteger<int64>(high+a+b+c+d+e).value+(isNaN(low)?10:0);
}
function Discard(value:float64):void{abs(value);floor(value);ceil(value);trunc(value);round(value);min(value);max(value);}
function result():int64{return Once();}`

type floatingMathInput struct {
	a, b uint64
	c, d uint32
}

func floatingMathInputs() []floatingMathInput {
	var values []floatingMathInput
	explicit := floatingClassificationInputs()[:16]
	for _, a := range explicit {
		for _, b := range explicit {
			values = append(values, floatingMathInput{a.wide, b.wide, a.narrow, b.narrow})
		}
	}
	values = append(values, floatingMathRoundingInputs()...)
	rng := rand.New(rand.NewSource(381627))
	for i := 0; i < 512; i++ {
		values = append(values, floatingMathInput{rng.Uint64(), rng.Uint64(), rng.Uint32(), rng.Uint32()})
	}
	return values
}

func floatingMathRoundingInputs() []floatingMathInput {
	var values []floatingMathInput
	for _, value := range []float64{-2.5, -2, -1.5, -1, -.5, -.25, 0, .25, .5, 1, 1.5, 2, 2.5, math.Ldexp(1, 23) - .5, math.Ldexp(1, 23) + .5, math.Ldexp(1, 24), math.Ldexp(1, 52) - .5, math.Ldexp(1, 52) + 1} {
		v := float32(value)
		for i := 0; i < 3; i++ {
			x, y := value, v
			if i == 1 {
				x = math.Nextafter(value, math.Inf(-1))
				y = math.Nextafter32(v, float32(math.Inf(-1)))
			}
			if i == 2 {
				x = math.Nextafter(value, math.Inf(1))
				y = math.Nextafter32(v, float32(math.Inf(1)))
			}
			values = append(values, floatingMathInput{math.Float64bits(x), math.Float64bits(-x), math.Float32bits(y), math.Float32bits(-y)})
		}
	}
	return values
}

func handwrittenFloatingMath(a, b float64) []float64 {
	negativeZero := math.Copysign(0, -1)
	return []float64{math.Abs(a), math.Floor(a), math.Ceil(a), math.Trunc(a), math.Round(a), min(a), max(a), min(a, b), max(a, b), min(b, a), max(b, a), min(a, b, negativeZero, 0), max(a, b, negativeZero, 0)}
}
func floatingMathBits64(value float64) uint64 {
	if math.IsNaN(value) {
		return 0x7ff8000000000000
	}
	return math.Float64bits(value)
}
func floatingMathBits32(value float32) uint32 {
	if math.IsNaN(float64(value)) {
		return 0x7fc00000
	}
	return math.Float32bits(value)
}
func handwrittenFloatingMathOnce() int64 {
	var count int64
	for tag := int64(1); tag <= 10; tag++ {
		count = count*11 + tag
	}
	return count*100 + 55
}

func TestCPPFrontendFloatingMathDifferential(t *testing.T) {
	m := floatingClassificationModule(t, floatingMathSource)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	harness := fmt.Sprintf(`
#include <iostream>
static void Write64(double v){std::cout<<(std::isnan(v)?std::uint64_t{0x7ff8000000000000}:std::bit_cast<std::uint64_t>(v))<<' ';}
static void Write32(float v){std::cout<<(std::isnan(v)?std::uint32_t{0x7fc00000}:std::bit_cast<std::uint32_t>(v))<<' ';}
int main(){std::uint64_t a,b;std::uint32_t c,d;while(std::cin>>a>>b>>c>>d){
 const auto wide=std::bit_cast<double>(a);const auto narrow=std::bit_cast<float>(c);
 %s(wide);for(auto x:%s(wide,std::bit_cast<double>(b)))Write64(x);
 for(auto x:%s(narrow,std::bit_cast<float>(d)))Write32(x);
 Write32(%s(narrow));Write32(%s());std::cout<<%s()<<'\n';}}
`, symbols["Discard"], symbols["Math64"], symbols["Math32"], symbols["Compose"], symbols["Context"], symbols["Once"])
	cpp = append(cpp, []byte(harness)...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	values := floatingMathInputs()
	for _, v := range values {
		fmt.Fprintln(&input, v.a, v.b, v.c, v.d)
		for _, x := range handwrittenFloatingMath(math.Float64frombits(v.a), math.Float64frombits(v.b)) {
			fmt.Fprint(&want, floatingMathBits64(x), " ")
		}
		for _, x := range handwrittenFloatingMath(float64(math.Float32frombits(v.c)), float64(math.Float32frombits(v.d))) {
			fmt.Fprint(&want, floatingMathBits32(float32(x)), " ")
		}
		composed := float32(math.Floor(math.Abs(float64(math.Float32frombits(v.c)))))
		fmt.Fprintln(&want, floatingMathBits32(composed), math.Float32bits(.25), handwrittenFloatingMathOnce())
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d rows per mode; 13 outputs per width, exact non-NaN bits, NaN classification, callbacks/contextual literals and all ten ordered effects", len(values))
}
