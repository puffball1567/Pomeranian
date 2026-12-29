package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"strings"
	"testing"
)

const floatingNeighborEffectsSource = `import {Override} from "./private.kirsrc";
function Step(count:Box<int64>,tag:int64,bits:uint64):float64{boxWrite(count,boxRead(count)*11+tag);return bitCast<float64>(bits);}
function Evaluate(x:uint64,y:uint64):{trace:int64,values:[5]float64,override:float64}{
 let count:Box<int64>=box(0);
 const sign=copySign(Step(count,1,x),Step(count,2,y));
 const after=nextAfter(Step(count,3,x),Step(count,4,y));
 const up=nextUp(Step(count,5,x));const down=nextDown(Step(count,6,x));
 let maybe=bitCast<float64>(x);if((x&uint64(1))==uint64(0)){maybe=nextAfter(Step(count,7,x),Step(count,8,y));}
 return {trace:boxRead(count),values:[sign,after,up,down,maybe],override:Override()};
}
function result():int64{return 0;}`

func floatingNeighborEffectsFiles() map[string]string {
	return map[string]string{"main.kirsrc": floatingNeighborEffectsSource, "private.kirsrc": `function nextUp(v:float64):float64{return v+41.0;}export function Override():float64{return nextUp(1.0);}`}
}

func testFloatingNeighborEffects(t *testing.T) {
	m := standardTextModule(t, floatingNeighborEffectsFiles(), "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	f := kir.Function{}
	for _, candidate := range m.Functions {
		if candidate.Name == "Evaluate" {
			f = candidate
		}
	}
	if f.Symbol == "" {
		t.Fatal("missing effects function")
	}
	trace, _, _ := kir.RecordFieldInfo(f.Result, "trace")
	values, _, _ := kir.RecordFieldInfo(f.Result, "values")
	override, _, _ := kir.RecordFieldInfo(f.Result, "override")
	h := fmt.Sprintf(`
#include <iostream>
static void Write(double v){std::cout<<(std::isnan(v)?std::uint64_t{0x7ff8000000000000}:std::bit_cast<std::uint64_t>(v))<<' ';}
int main(){std::uint64_t x,y;while(std::cin>>x>>y){const auto r=%s(x,y);std::cout<<r.F%d<<' ';for(auto v:r.F%d)Write(v);Write(r.F%d);std::cout<<'\n';}}`, f.Symbol, trace, values, override)
	var input, want strings.Builder
	rows := floatingNeighborInputs()[:256]
	for _, r := range rows {
		fmt.Fprintln(&input, r.a, r.b)
		calls := int64(6)
		if r.a&1 == 0 {
			calls = 8
		}
		trace := int64(0)
		for tag := int64(1); tag <= calls; tag++ {
			trace = trace*11 + tag
		}
		fmt.Fprint(&want, trace, " ")
		a, b := math.Float64frombits(r.a), math.Float64frombits(r.b)
		for _, v := range handwrittenFloatingNeighbors64(a, b) {
			fmt.Fprint(&want, floatingMathBits64(v), " ")
		}
		maybe := a
		if calls == 8 {
			maybe = handwrittenNextAfter64(a, b)
		}
		fmt.Fprint(&want, floatingMathBits64(maybe), " ", math.Float64bits(42), " \n")
	}
	checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "asan", "lsan", "valgrind"})
	t.Logf("%d ordered-effect rows; six/eight mutable borrows and a private-module builtin shadow", len(rows))
}
