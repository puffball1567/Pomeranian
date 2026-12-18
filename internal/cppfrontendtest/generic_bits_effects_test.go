package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math/bits"
	"os"
	"strings"
	"testing"
)

const genericBitEffectsSource = `import cpp {Mark} from "variadic_order";
function Touch<T extends unsignedInteger>(a:T,digit:int64):T{Mark(digit);return a;}
function Values<T extends unsignedInteger,C extends integer>(a:T,c:C):[6]T{const floor=bitFloor(Touch(a,1));const ceil=bitCeil(Touch(a,2));const bits=reverseBits(Touch(a,3));const bytes=reverseBytes(Touch(a,4));const left=Touch(a,5);const right=Touch(a,6);return [floor,ceil,bits,bytes,rotateLeft(left,c),rotateRight(right,c)];}
function Width<T extends unsignedInteger>(a:T):int64{return bitWidth(Touch(a,7));}
function Single<T extends unsignedInteger>(a:T):boolean{return hasSingleBit(Touch(a,8));}
function Rotate<T extends unsignedInteger,C extends integer>(a:T,c:C):T{return rotateLeft(a,c);}
function Observe(flag:boolean):{values:[6]uint8,width:int64,single:boolean}{if(flag){return {values:Values(uint8(4),int8(-1)),width:Width(uint8(4)),single:Single(uint8(4))};}return {values:[uint8(0),uint8(0),uint8(0),uint8(0),uint8(0),uint8(0)],width:0,single:false};}
function Actuals(flag:boolean):uint8{return flag?Rotate(uint8(Mark(1)),Mark(2)):uint8(0);}
function result():int64{return 42;}`

func genericBitEffectsModule(t *testing.T) kir.Module {
	t.Helper()
	data, err := generateCPPImport(t, genericBitEffectsSource, sourcecompiler.Options{Emit: "kir", CPPBindings: traceFixtureCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = kir.EmitCPP(m); err != nil {
		t.Fatal(err)
	}
	return m
}

func testGenericBitEffects(t *testing.T) {
	m := genericBitEffectsModule(t)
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
	fn := functions["Observe"]
	values, _, _ := kir.RecordFieldInfo(fn.Result, "values")
	w, _, _ := kir.RecordFieldInfo(fn.Result, "width")
	single, _, _ := kir.RecordFieldInfo(fn.Result, "single")
	fmt.Fprintf(&h, "variadic_order::trace_value=0;variadic_order::call_count=0;const auto v=%s(flag!=0);for(const auto x:v.F%d)std::cout<<static_cast<unsigned>(x)<<' ';std::cout<<v.F%d<<' '<<v.F%d<<' '<<variadic_order::trace()<<' '<<variadic_order::calls()<<' ';", fn.Symbol, values, w, single)
	fmt.Fprintf(&h, "variadic_order::trace_value=0;variadic_order::call_count=0;const auto a=%s(flag!=0);std::cout<<static_cast<unsigned>(a)<<' '<<variadic_order::trace()<<' '<<variadic_order::calls()<<'\\n';}}", functions["Actuals"].Symbol)
	for _, flag := range []bool{false, true, false, true} {
		fmt.Fprintln(&input, boolDigit(flag))
		want.WriteString(handwrittenGenericBitEffects(flag))
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("eight operand effects trace 12345678 once; rotation actuals trace 12 once; unreached branches make zero calls")
}

func handwrittenGenericBitEffects(flag bool) string {
	var out strings.Builder
	var trace, calls int64
	touch := func(digit int64) uint8 { trace = trace*10 + digit; calls++; return 4 }
	var values [6]uint8
	var width int
	var single bool
	if flag {
		floor := touch(1)
		ceil := touch(2)
		values = [6]uint8{uint8(1) << (bits.Len8(floor) - 1), uint8(1) << bits.Len8(ceil-1), bits.Reverse8(touch(3)), touch(4), bits.RotateLeft8(touch(5), -1), bits.RotateLeft8(touch(6), 1)}
		width = bits.Len8(touch(7))
		v := touch(8)
		single = v != 0 && v&(v-1) == 0
	}
	for _, v := range values {
		fmt.Fprint(&out, v, " ")
	}
	fmt.Fprint(&out, width, " ", boolDigit(single), " ", trace, " ", calls, " ")
	trace, calls = 0, 0
	var actual uint8
	if flag {
		mark := func(digit int64) int64 { trace = trace*10 + digit; calls++; return digit }
		a, c := uint8(mark(1)), mark(2)
		actual = bits.RotateLeft8(a, int(c%8))
	}
	fmt.Fprintln(&out, actual, trace, calls)
	return out.String()
}
