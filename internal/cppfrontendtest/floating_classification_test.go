package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"math/rand"
	"strings"
	"testing"
)

const floatingClassificationSource = `
function Classify64(value:float64):int64 {
 return (isFinite(value)?1:0)+(isNaN(value)?2:0)+(isInfinite(value)?4:0)+(signBit(value)?8:0);
}
function Classify32(value:float32):int64 {
 const predicates:[4]boolean=[isFinite(value),isNaN(value),isInfinite(value),signBit(value)];
 return (predicates[0]?1:0)+(predicates[1]?2:0)+(predicates[2]?4:0)+(predicates[3]?8:0);
}
function Callback(value:float64):boolean {const classify=(x:float64):boolean=>isNaN(x);return classify(value);}
function Discard(value:float64):void {isFinite(value);isNaN(value);isInfinite(value);signBit(value);}
function Tick(count:Box<int64>):float64 {const old=boxRead(count);boxWrite(count,old+1);return 0.0;}
function Once():int64 {
 let count:Box<int64>=box(0);const finite=isFinite(Tick(count));const nan=isNaN(Tick(count));
 const calls=boxRead(count);return calls+(finite?10:0)+(nan?100:0);
}
function result():int64{return Classify64(1.25);}`

type floatingClassificationInput struct {
	wide   uint64
	narrow uint32
}

func floatingClassificationInputs() []floatingClassificationInput {
	wide := []uint64{0, 1 << 63, math.Float64bits(1), math.Float64bits(-1), 1, 1<<63 | 1, 0x000fffffffffffff, 0x0010000000000000, math.Float64bits(math.MaxFloat64), math.Float64bits(-math.MaxFloat64), 0x7ff0000000000000, 0xfff0000000000000, 0x7ff8000000000000, 0xfff8000000000000, 0x7ff0000000000001, 0xfff0000000000001}
	narrow := []uint32{0, 1 << 31, math.Float32bits(1), math.Float32bits(-1), 1, 1<<31 | 1, 0x007fffff, 0x00800000, math.Float32bits(math.MaxFloat32), math.Float32bits(-math.MaxFloat32), 0x7f800000, 0xff800000, 0x7fc00000, 0xffc00000, 0x7f800001, 0xff800001}
	var values []floatingClassificationInput
	for i, bits := range wide {
		values = append(values, floatingClassificationInput{bits, narrow[i]})
	}
	rng := rand.New(rand.NewSource(958731))
	for i := 0; i < 512; i++ {
		values = append(values, floatingClassificationInput{rng.Uint64(), rng.Uint32()})
	}
	return values
}

func handwrittenFloatingClassification(value float64) int64 {
	var result int64
	if !math.IsInf(value, 0) && !math.IsNaN(value) {
		result |= 1
	}
	if math.IsNaN(value) {
		result |= 2
	}
	if math.IsInf(value, 0) {
		result |= 4
	}
	if math.Signbit(value) {
		result |= 8
	}
	return result
}

func floatingClassificationModule(t *testing.T, source string) kir.Module {
	t.Helper()
	data, diagnostic, err := invoke(t, buildFrontend(t), source)
	if err != nil || diagnostic != "" {
		t.Fatal(err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestCPPFrontendFloatingClassificationDifferential(t *testing.T) {
	m := floatingClassificationModule(t, floatingClassificationSource)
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
int main(){std::uint64_t a;std::uint32_t b;while(std::cin>>a>>b){
 const double wide=std::bit_cast<double>(a);const float narrow=std::bit_cast<float>(b);
 %s(wide);std::cout<<%s(wide)<<' '<<%s(narrow)<<' '<<%s(wide)<<' '<<%s()<<'\n';}}
`, symbols["Discard"], symbols["Classify64"], symbols["Classify32"], symbols["Callback"], symbols["Once"])
	cpp = append(cpp, []byte(harness)...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	values := floatingClassificationInputs()
	for _, v := range values {
		wide, narrow := math.Float64frombits(v.wide), float64(math.Float32frombits(v.narrow))
		fmt.Fprintln(&input, v.wide, v.narrow)
		nan := 0
		if math.IsNaN(wide) {
			nan = 1
		}
		fmt.Fprintln(&want, handwrittenFloatingClassification(wide), handwrittenFloatingClassification(narrow), nan, 12)
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d inputs × two widths: four predicates, signed zero/subnormals/infinities/signed quiet/signaling NaNs, callbacks and exactly-once owner effects", len(values))
}

func TestCPPFrontendFloatingClassificationCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{floatingClassificationSource, false}}
	for _, expression := range []string{
		"isFinite()", "isNaN(1.0,2.0)", "isInfinite(1)", "signBit(true)", "isFinite(\"1\")", "isNaN([1.0])",
		"isFinite<float64>(1.0)", "isNaN<int64>(1.0)", "isInfinite<float32>(float32(1.0))", "signBit<float64>(1.0)",
	} {
		cases = append(cases, compilerMemoryCase{"function result():boolean{return " + expression + ";}", true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
}
