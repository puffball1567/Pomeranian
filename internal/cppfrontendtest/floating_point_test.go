package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"math/rand"
	"strings"
	"testing"
)

const floatingPointDeclarations = `
type Real=float64;
function Arithmetic64(a:Real,b:Real):Real{let sum=a+b;const diff=a-b;sum*=diff;sum/=b;return sum;}
function Arithmetic32(a:float32,b:float32):float32{let sum=a+b;const diff=a-b;sum*=diff;sum/=b;return sum;}
function Narrow(a:float64):float32{return float32(a);}
function Widen(a:float32):float64{return float64(a);}
function Signed(a:int64):float64{return float64(a)+float64(float32(a));}
function Unsigned(a:uint64):float64{return float64(a)+float64(float32(a));}
function Contract64(a:float64,b:float64):float64{return a*b-1.0;}
function Contract32(a:float32,b:float32):float32{return a*b-1.0;}
function Comparisons(a:float64,b:float64):int64{
 return (a==b?1:0)+(a!=b?2:0)+(a<b?4:0)+(a<=b?8:0)+(a>b?16:0)+(a>=b?32:0)
 +(a==a?64:0)+(a!=a?128:0)+(a<a?256:0)+(a<=a?512:0)+(a>a?1024:0)+(a>=a?2048:0);
}
function Shapes(a:float64):float64{
 let values:[2]float64=[a,.125];values[0]+=values[1];
 let record:{value:float64}={value:values[0]};record.value*=2;
 const f=(x:float64):float64=>x+1.25;
 return f(record.value);
}
function Literal():float64{let a:float32=1_000.2_5e-2;let b:float64=1.;let c:float64=-.5;return float64(a)+b+c;}
function Defaults(a:float32=.25):float32{a++;a--;return +(-(-a));}
function DefaultCall():float32{return Defaults();}
`

const floatingPointSource = floatingPointDeclarations + `function result():int64{return Comparisons(1.25,2.5);}`

type floatingInput struct {
	a, b     uint64
	c, d     uint32
	signed   int64
	unsigned uint64
}

func floatingInputs() []floatingInput {
	values64 := []float64{0, math.Copysign(0, -1), 1, -1, .1, -1.25, math.SmallestNonzeroFloat64, math.MaxFloat64, math.Inf(1), math.Inf(-1), math.NaN(), math.Float64frombits(0x7ff0000000000001), 1 + math.Ldexp(1, -27), 1 - math.Ldexp(1, -27), math.Ldexp(1, 53) + 2, math.Ldexp(1, 127) * (2 - math.Ldexp(1, -23)), math.Ldexp(1, 127) * (2 - math.Ldexp(1, -24))}
	// Include the narrowing overflow boundary and neighboring representable doubles.
	threshold := math.Ldexp(1, 128) - math.Ldexp(1, 103)
	values64 = append(values64, math.Nextafter(threshold, 0), threshold, math.Nextafter(threshold, math.Inf(1)), -math.Nextafter(threshold, 0), -threshold)
	values32 := []float32{0, float32(math.Copysign(0, -1)), 1, -1, .1, -1.25, math.SmallestNonzeroFloat32, math.MaxFloat32, float32(math.Inf(1)), float32(math.Inf(-1)), float32(math.NaN()), math.Float32frombits(0x7f800001), 1 + float32(math.Ldexp(1, -13)), 1 - float32(math.Ldexp(1, -13))}
	integers := []int64{-1 << 63, 1<<63 - 1, -1, 0, 1, 1<<24 - 1, 1<<24 + 1, 1<<53 - 1, 1<<53 + 1}
	var cases []floatingInput
	for i, a := range values64 {
		for j, b := range values64 {
			cases = append(cases, floatingInput{math.Float64bits(a), math.Float64bits(b), math.Float32bits(values32[i%len(values32)]), math.Float32bits(values32[j%len(values32)]), integers[(i+j)%len(integers)], uint64(integers[(i*3+j)%len(integers)])})
		}
	}
	r := rand.New(rand.NewSource(78531))
	for i := 0; i < 512; i++ {
		cases = append(cases, floatingInput{r.Uint64(), r.Uint64(), r.Uint32(), r.Uint32(), int64(r.Uint64()), r.Uint64()})
	}
	return cases
}

func float64Bits(v float64) uint64 {
	if math.IsNaN(v) {
		return 0x7ff8000000000000
	}
	return math.Float64bits(v)
}
func float32Bits(v float32) uint32 {
	if math.IsNaN(float64(v)) {
		return 0x7fc00000
	}
	return math.Float32bits(v)
}

func floatingHarness(m kir.Module) string {
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	var h strings.Builder
	h.WriteString(floatingPointReference)
	h.WriteString(`
#include <iostream>
int main() {
  std::uint64_t u,v,n;
  std::uint32_t p,q;
  std::int64_t s;
  while (std::cin >> u >> v >> p >> q >> s >> n) {
    const double a = std::bit_cast<double>(u), b = std::bit_cast<double>(v);
    const float c = std::bit_cast<float>(p), d = std::bit_cast<float>(q);
    const std::array<std::uint64_t, 12> actual{`)
	for _, call := range []struct{ bits, name, args string }{{"Bits64", "Arithmetic64", "a,b"}, {"Bits32", "Arithmetic32", "c,d"}, {"Bits32", "Narrow", "a"}, {"Bits64", "Widen", "c"}, {"Bits64", "Signed", "s"}, {"Bits64", "Unsigned", "n"}, {"Bits64", "Contract64", "a,b"}, {"Bits32", "Contract32", "c,d"}, {"", "Comparisons", "a,b"}, {"Bits64", "Shapes", "a"}, {"Bits64", "Literal", ""}, {"Bits32", "DefaultCall", ""}} {
		value := symbols[call.name] + "(" + call.args + ")"
		if call.bits != "" {
			value = call.bits + "(" + value + ")"
		}
		h.WriteString("static_cast<std::uint64_t>(" + value + "),")
	}
	h.WriteString(`};
    const auto expected = FloatingReference(a, b, c, d, s, n);
    if (actual != expected) {
      std::cerr << "different results for " << u << ' ' << v << ' ' << p << ' ' << q << ' ' << s << ' ' << n << '\n';
      for (auto value : actual) std::cerr << value << ' ';
      std::cerr << "\nexpected ";
      for (auto value : expected) std::cerr << value << ' ';
      std::cerr << '\n';
      return 1;
    }
    std::cout << "ok\n";
  }
}
`)
	return h.String()
}

func checkFloatingProgram(t *testing.T, modes []string) {
	t.Helper()
	data, diag, err := invoke(t, buildFrontend(t), floatingPointSource)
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
	cpp = append(cpp, []byte(floatingHarness(m))...)
	var input strings.Builder
	cases := floatingInputs()
	for _, c := range cases {
		fmt.Fprintln(&input, c.a, c.b, c.c, c.d, c.signed, c.unsigned)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), input.String(), strings.Repeat("ok\n", len(cases)), modes, "-ffp-contract=off")
	t.Logf("%d bit-pattern input pairs x 12 results per executed mode match handwritten C++; NaNs compared by class, other floats by exact bits", len(cases))
}

func TestCPPFrontendFloatingPointDifferential(t *testing.T) {
	checkFloatingProgram(t, []string{"O0", "O2", "gcc"})
}
func TestCPPFrontendFloatingPointNativeMemory(t *testing.T) {
	checkFloatingProgram(t, []string{"asan", "lsan", "valgrind"})
}
