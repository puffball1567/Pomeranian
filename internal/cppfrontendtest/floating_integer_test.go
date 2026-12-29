package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"math/big"
	"strings"
	"testing"
)

func floatingIntegerSource() string {
	var source strings.Builder
	for _, width := range []int{64, 32} {
		for _, bits := range []int{8, 16, 32, 64} {
			for _, prefix := range []string{"int", "uint"} {
				typ := fmt.Sprintf("%s%d", prefix, bits)
				fmt.Fprintf(&source, "function Try%s_%d(value:float%d):{ok:boolean,value:%s}{return tryInteger<%s>(value);}\n", typ, width, width, typ, typ)
			}
		}
	}
	source.WriteString(`
type Small=int8;
function Compose(value:float64):int64 {
 const convert=(x:float64):{ok:boolean,value:Small}=>tryInteger<Small>(x);
 const results=map([value,value],convert);
 const {ok,value:integer}=results[1];return ok?int64(integer):0;
}
function Next(count:Box<int64>):float64{boxWrite(count,boxRead(count)+1);return 255.5;}
function Once():int64 {
 let count:Box<int64>=box(0);const a=tryInteger<uint8>(Next(count));const b=tryInteger<int8>(Next(count));
 return boxRead(count)+(a.ok?int64(a.value):0)+(!b.ok?1000:0)+int64(b.value);
}
function Discard(value:float64):void{tryInteger<int64>(value);}
function result():int64{return Compose(12.75);}`)
	return source.String()
}

// Use exact rational/integer arithmetic, not the generated C++ floating bounds
// or a possibly out-of-range Go machine conversion, as the reference.
func handwrittenFloatingInteger(value float64, bits int, signed bool) (bool, string) {
	rational := new(big.Rat).SetFloat64(value)
	if rational == nil {
		return false, "0"
	}
	integer := new(big.Int).Quo(rational.Num(), rational.Denom())
	power := bits
	if signed {
		power--
	}
	upper := new(big.Int).Lsh(big.NewInt(1), uint(power))
	lower := new(big.Int)
	if signed {
		lower.Neg(upper)
	}
	if integer.Cmp(lower) < 0 || integer.Cmp(upper) >= 0 {
		return false, "0"
	}
	return true, integer.String()
}

func floatingIntegerInputs() []floatingClassificationInput {
	values := floatingClassificationInputs()
	for _, bits := range []int{8, 16, 32, 64} {
		for _, signed := range []bool{true, false} {
			power := bits
			if signed {
				power--
			}
			upper := math.Ldexp(1, power)
			lower := 0.0
			if signed {
				lower = -upper
			}
			for _, boundary := range []float64{lower, upper} {
				for _, delta := range []float64{-1.25, -1, -.75, -.25, 0, .25, .75, 1, 1.25} {
					wide := boundary + delta
					narrow := float32(wide)
					values = append(values,
						floatingClassificationInput{math.Float64bits(wide), math.Float32bits(narrow)},
						floatingClassificationInput{math.Float64bits(math.Nextafter(wide, math.Inf(-1))), math.Float32bits(math.Nextafter32(narrow, float32(math.Inf(-1))))},
						floatingClassificationInput{math.Float64bits(math.Nextafter(wide, math.Inf(1))), math.Float32bits(math.Nextafter32(narrow, float32(math.Inf(1))))})
				}
			}
		}
	}
	return values
}

func TestCPPFrontendFloatingIntegerDifferential(t *testing.T) {
	m := floatingClassificationModule(t, floatingIntegerSource())
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	var harness strings.Builder
	harness.WriteString("\n#include <iostream>\nint main(){std::uint64_t a;std::uint32_t b;while(std::cin>>a>>b){const double wide=std::bit_cast<double>(a);const float narrow=std::bit_cast<float>(b);\n")
	fmt.Fprintf(&harness, "%s(wide);\n", symbols["Discard"])
	for _, width := range []int{64, 32} {
		argument := "wide"
		if width == 32 {
			argument = "narrow"
		}
		for _, bits := range []int{8, 16, 32, 64} {
			for _, prefix := range []string{"int", "uint"} {
				name := fmt.Sprintf("Try%s%d_%d", prefix, bits, width)
				wideType := "std::int64_t"
				if prefix == "uint" {
					wideType = "std::uint64_t"
				}
				fmt.Fprintf(&harness, "{const auto r=%s(%s);std::cout<<r.F0<<' '<<static_cast<%s>(r.F1)<<' ';}\n", symbols[name], argument, wideType)
			}
		}
	}
	fmt.Fprintf(&harness, "std::cout<<%s(wide)<<' '<<%s()<<'\\n';}}\n", symbols["Compose"], symbols["Once"])
	cpp = append(cpp, []byte(harness.String())...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	values := floatingIntegerInputs()
	for _, v := range values {
		fmt.Fprintln(&input, v.wide, v.narrow)
		for _, value := range []float64{math.Float64frombits(v.wide), float64(math.Float32frombits(v.narrow))} {
			for _, bits := range []int{8, 16, 32, 64} {
				for _, signed := range []bool{true, false} {
					ok, integer := handwrittenFloatingInteger(value, bits, signed)
					flag := 0
					if ok {
						flag = 1
					}
					fmt.Fprint(&want, flag, " ", integer, " ")
				}
			}
		}
		_, composed := handwrittenFloatingInteger(math.Float64frombits(v.wide), 8, true)
		fmt.Fprintln(&want, composed, 1257)
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-fsanitize=float-cast-overflow")
	t.Logf("%d IEEE/random/boundary pairs × 16 conversions per active mode, plus alias/callback/array/destructuring and single-evaluation owner effects", len(values))
}
