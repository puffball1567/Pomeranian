package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"math/rand"
	"strings"
	"testing"
)

const complexValueDeclarations = `
type Phasor=complex128;
function Add128(a:Phasor,b:Phasor):Phasor{return a+b;}
function Sub128(a:Phasor,b:Phasor):Phasor{return a-b;}
function Mul128(a:Phasor,b:Phasor):Phasor{return a*b;}
function Div128(a:Phasor,b:Phasor):Phasor{return a/b;}
function Neg128(a:Phasor):Phasor{return +(-a);}
function Add64(a:complex64,b:complex64):complex64{return a+b;}
function Sub64(a:complex64,b:complex64):complex64{return a-b;}
function Mul64(a:complex64,b:complex64):complex64{return a*b;}
function Div64(a:complex64,b:complex64):complex64{return a/b;}
function Neg64(a:complex64):complex64{return +(-a);}
function Equal<T extends comparable>(a:T,b:T):boolean{return a==b;}
function Identity<T>(a:T):T{return a;}
function Compare128(a:Phasor,b:Phasor):int64{
 const left:{value:Phasor}={value:a};const right:{value:Phasor}={value:b};
 return (a==b?1:0)+(a!=b?2:0)+(Equal(a,a)?4:0)+(left==right?8:0)+([a,b]==[b,a]?16:0);
}
function Compare64(a:complex64,b:complex64):int64{
 const left:{value:complex64}={value:a};const right:{value:complex64}={value:b};
 return (a==b?1:0)+(a!=b?2:0)+(Equal(a,a)?4:0)+(left==right?8:0)+([a,b]==[b,a]?16:0);
}
function Create128(a:float64,b:float64):Phasor{return Phasor(a,b);}
function Create64(a:float32,b:float32):complex64{return complex64(a,b);}
function Real128(a:Phasor):float64{return real(a);}
function Imag128(a:Phasor):float64{return imag(a);}
function Real64(a:complex64):float32{return real(a);}
function Imag64(a:complex64):float32{return imag(a);}
function Shapes(a:Phasor,b:Phasor):Phasor{
 let values:[2]Phasor=[a,b];values[0]+=b;values[1]*=a;
 let record:{value:Phasor}={value:values[0]};record.value-=values[1];
 const callback=(z:Phasor):Phasor=>Identity(z);
 return callback(record.value);
}
function Pick(a:Phasor,b:Phasor,choose:boolean):Phasor{return choose?a:b;}
function Literals():Phasor{return complex128(1.25,-.5)+complex128(2,3);}
`

const complexValueSource = complexValueDeclarations + `function result():int64{return real(Literals())==3.25?1:0;}`

//go:noinline
func handwrittenComplex128(a, b complex128) []complex128 {
	return []complex128{a + b, a - b, a * b, a / b, -a, (a + b) - (b * a), a}
}

//go:noinline
func handwrittenComplex64(a, b complex64) []complex64 {
	return []complex64{a + b, a - b, a * b, a / b, -a}
}

func complexComparison[T complex64 | complex128](a, b T) int64 {
	var n int64
	if a == b {
		n += 1
	}
	if a != b {
		n += 2
	}
	if a == a {
		n += 4
	}
	if (struct{ value T }{a}) == (struct{ value T }{b}) {
		n += 8
	}
	if ([2]T{a, b}) == ([2]T{b, a}) {
		n += 16
	}
	return n
}

type complexInput struct {
	a, b, c, d float64
	w, x, y, z float32
}

func complexInputs() []complexInput {
	wide := []float64{0, math.Copysign(0, -1), 1, -1, .1, math.SmallestNonzeroFloat64, math.MaxFloat64, math.Inf(1), math.Inf(-1), math.NaN(), math.Float64frombits(0x7ff0000000000001)}
	narrow := []float32{0, float32(math.Copysign(0, -1)), 1, -1, .1, math.SmallestNonzeroFloat32, math.MaxFloat32, float32(math.Inf(1)), float32(math.Inf(-1)), float32(math.NaN()), math.Float32frombits(0x7f800001)}
	var cases []complexInput
	for a := range wide {
		for b := range wide {
			for c := range wide {
				for d := range wide {
					cases = append(cases, complexInput{wide[a], wide[b], wide[c], wide[d], narrow[a], narrow[b], narrow[c], narrow[d]})
				}
			}
		}
	}
	rng := rand.New(rand.NewSource(951703))
	for i := 0; i < 256; i++ {
		cases = append(cases, complexInput{
			math.Float64frombits(rng.Uint64()), math.Float64frombits(rng.Uint64()), math.Float64frombits(rng.Uint64()), math.Float64frombits(rng.Uint64()),
			math.Float32frombits(rng.Uint32()), math.Float32frombits(rng.Uint32()), math.Float32frombits(rng.Uint32()), math.Float32frombits(rng.Uint32()),
		})
	}
	return cases
}

func complexExpected(c complexInput) string {
	a, b := complex(c.a, c.b), complex(c.c, c.d)
	x, y := complex(c.w, c.x), complex(c.y, c.z)
	var out strings.Builder
	for _, z := range handwrittenComplex128(a, b) {
		fmt.Fprintf(&out, "%d %d ", float64Bits(real(z)), float64Bits(imag(z)))
	}
	for _, z := range handwrittenComplex64(x, y) {
		fmt.Fprintf(&out, "%d %d ", float32Bits(real(z)), float32Bits(imag(z)))
	}
	fmt.Fprintf(&out, "%d %d\n", complexComparison(a, b), complexComparison(x, y))
	return out.String()
}

func complexHarness(m kir.Module) string {
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	var h strings.Builder
	h.WriteString(`
#include <iostream>
static std::uint64_t ComplexBits(double v){return std::isnan(v)?UINT64_C(0x7ff8000000000000):std::bit_cast<std::uint64_t>(v);}
static std::uint32_t ComplexBits(float v){return std::isnan(v)?UINT32_C(0x7fc00000):std::bit_cast<std::uint32_t>(v);}
int main(){std::uint64_t ar,ai,br,bi;std::uint32_t xr,xi,yr,yi;
while(std::cin>>ar>>ai>>br>>bi>>xr>>xi>>yr>>yi){`)
	fmt.Fprintf(&h, "auto a=%s(std::bit_cast<double>(ar),std::bit_cast<double>(ai));auto b=%s(std::bit_cast<double>(br),std::bit_cast<double>(bi));", symbols["Create128"], symbols["Create128"])
	fmt.Fprintf(&h, "auto x=%s(std::bit_cast<float>(xr),std::bit_cast<float>(xi));auto y=%s(std::bit_cast<float>(yr),std::bit_cast<float>(yi));", symbols["Create64"], symbols["Create64"])
	for _, call := range []struct{ name, args, width string }{
		{"Add128", "a,b", "128"}, {"Sub128", "a,b", "128"}, {"Mul128", "a,b", "128"}, {"Div128", "a,b", "128"}, {"Neg128", "a", "128"}, {"Shapes", "a,b", "128"}, {"Pick", "a,b,true", "128"},
		{"Add64", "x,y", "64"}, {"Sub64", "x,y", "64"}, {"Mul64", "x,y", "64"}, {"Div64", "x,y", "64"}, {"Neg64", "x", "64"},
	} {
		fmt.Fprintf(&h, "{auto z=%s(%s);std::cout<<ComplexBits(%s(z))<<' '<<ComplexBits(%s(z))<<' ';}", symbols[call.name], call.args, symbols["Real"+call.width], symbols["Imag"+call.width])
	}
	fmt.Fprintf(&h, "std::cout<<%s(a,b)<<' '<<%s(x,y)<<'\\n';}}\n", symbols["Compare128"], symbols["Compare64"])
	return h.String()
}

func TestCPPFrontendComplexValuesDifferential(t *testing.T) {
	data, diag, err := invoke(t, buildFrontend(t), complexValueSource)
	if err != nil || diag != "" {
		t.Fatalf("frontend: %v %s", err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(complexHarness(m))...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	cases := complexInputs()
	for _, c := range cases {
		fmt.Fprintln(&input, math.Float64bits(c.a), math.Float64bits(c.b), math.Float64bits(c.c), math.Float64bits(c.d), math.Float32bits(c.w), math.Float32bits(c.x), math.Float32bits(c.y), math.Float32bits(c.z))
		want.WriteString(complexExpected(c))
	}
	modes := []string{"O0", "O2", "gcc", "asan", "valgrind"}
	checkMapNativeModes(t, cpp, input.String(), want.String(), modes)
	t.Logf("%d component-pattern inputs x 26 component/comparison results x %d modes = %d matches to handwritten Go; NaNs compared by classification, all other values by exact bits", len(cases), len(modes), len(cases)*26*len(modes))
}
