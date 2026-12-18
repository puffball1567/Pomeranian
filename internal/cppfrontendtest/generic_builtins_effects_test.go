package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"math/bits"
	"os"
	"strings"
	"testing"
)

const genericBuiltinEffectsSource = `import cpp {Mark} from "variadic_order";
function Minimum<T extends number>(a:T,b:T,c:T):T{return min(a,b,c);}
function Maximum<T extends number>(a:T,b:T,c:T):T{return max(a,b,c);}
function Touch<T extends floating>(a:T,digit:int64):T{Mark(digit);return a;}
function FloatValues<T extends floating>(a:T):[5]T{return [abs(Touch(a,1)),floor(Touch(a,2)),ceil(Touch(a,3)),trunc(Touch(a,4)),round(Touch(a,5))];}
function FloatFlags<T extends floating>(a:T):[4]boolean{return [isFinite(Touch(a,6)),isNaN(Touch(a,7)),isInfinite(Touch(a,8)),signBit(Touch(a,9))];}
function TouchBits<T extends unsignedInteger>(a:T,digit:int64):T{Mark(digit);return a;}
function Bits<T extends unsignedInteger>(a:T):[3]int64{return [popcount(TouchBits(a,1)),countLeadingZeros(TouchBits(a,2)),countTrailingZeros(TouchBits(a,3))];}
function ObserveMinimum(flag:boolean):int64{return flag?Minimum(Mark(1),Mark(2),Mark(3)):0;}
function ObserveMaximum(flag:boolean):int64{return flag?Maximum(Mark(1),Mark(2),Mark(3)):0;}
function ObserveFloats(flag:boolean):{values:[5]float64,flags:[4]boolean}{if(flag){return {values:FloatValues(-1.25),flags:FloatFlags(-1.25)};}return {values:[0.0,0.0,0.0,0.0,0.0],flags:[false,false,false,false]};}
function ObserveBits(flag:boolean):[3]int64{return flag?Bits(uint8(0)):[0,0,0];}
function result():int64{return ObserveMinimum(true);}`

func genericBuiltinEffectsModule(t *testing.T) kir.Module {
	t.Helper()
	data, err := generateCPPImport(t, genericBuiltinEffectsSource, sourcecompiler.Options{Emit: "kir", CPPBindings: traceFixtureCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := kir.EmitCPP(m); err != nil {
		t.Fatal(err)
	}
	return m
}

func testGenericBuiltinEffects(t *testing.T) {
	m := genericBuiltinEffectsModule(t)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	header, err := os.ReadFile("testdata/variadic_order.hpp")
	if err != nil {
		t.Fatal(err)
	}
	cpp = []byte(strings.ReplaceAll(string(cpp), `#include "variadic_order.hpp"`, strings.TrimPrefix(string(header), "#pragma once\n")))
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	var h, input, want strings.Builder
	h.WriteString("\n#include <iostream>\nint main(){int flag;while(std::cin>>flag){")
	for i, name := range []string{"ObserveMinimum", "ObserveMaximum", "ObserveFloats", "ObserveBits"} {
		fn := functions[name]
		fmt.Fprintf(&h, "{variadic_order::trace_value=0;variadic_order::call_count=0;const auto v=%s(flag!=0);", fn.Symbol)
		switch {
		case i < 2:
			h.WriteString("std::cout<<v<<' ';")
		case i == 2:
			value, _, _ := kir.RecordFieldInfo(fn.Result, "values")
			flags, _, _ := kir.RecordFieldInfo(fn.Result, "flags")
			fmt.Fprintf(&h, "for(const auto x:v.F%d)std::cout<<std::bit_cast<std::uint64_t>(x)<<' ';for(const auto b:v.F%d)std::cout<<b<<' ';", value, flags)
		default:
			h.WriteString("for(const auto x:v)std::cout<<x<<' ';")
		}
		h.WriteString("std::cout<<variadic_order::trace()<<' '<<variadic_order::calls()<<' ';}")
	}
	h.WriteString("std::cout<<'\\n';}}")
	for _, flag := range []bool{false, true, false, true} {
		fmt.Fprintln(&input, boolDigit(flag))
		want.WriteString(handwrittenGenericBuiltinEffects(flag))
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("min/max actuals and bit operands trace 123 exactly once, float math/predicates trace 123456789 once, unreached branches make zero calls")
}

func handwrittenGenericBuiltinEffects(flag bool) string {
	var out strings.Builder
	for i := 0; i < 4; i++ {
		var trace, calls int64
		mark := func(digit int64) { trace = trace*10 + digit; calls++ }
		switch {
		case i < 2:
			var result int64
			if flag {
				value := func(digit int64) int64 { mark(digit); return digit }
				a, b, c := value(1), value(2), value(3)
				result = min(a, b, c)
				if i == 1 {
					result = max(a, b, c)
				}
			}
			fmt.Fprint(&out, result, " ")
		case i == 2:
			var values [5]float64
			var predicates [4]bool
			if flag {
				touch := func(digit int64) float64 { mark(digit); return -1.25 }
				values = [5]float64{math.Abs(touch(1)), math.Floor(touch(2)), math.Ceil(touch(3)), math.Trunc(touch(4)), math.Round(touch(5))}
				finite := touch(6)
				predicates = [4]bool{!math.IsInf(finite, 0) && !math.IsNaN(finite), math.IsNaN(touch(7)), math.IsInf(touch(8), 0), math.Signbit(touch(9))}
			}
			for _, v := range values {
				fmt.Fprint(&out, math.Float64bits(v), " ")
			}
			for _, b := range predicates {
				fmt.Fprint(&out, boolDigit(b), " ")
			}
		default:
			var values [3]int
			if flag {
				touch := func(digit int64) uint8 { mark(digit); return 0 }
				values = [3]int{bits.OnesCount8(touch(1)), bits.LeadingZeros8(touch(2)), bits.TrailingZeros8(touch(3))}
			}
			for _, v := range values {
				fmt.Fprint(&out, v, " ")
			}
		}
		fmt.Fprint(&out, trace, " ", calls, " ")
	}
	out.WriteByte('\n')
	return out.String()
}
