package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strconv"
	"strings"
	"testing"
)

const genericIntegerTextEffectsSource = `import cpp {Mark} from "variadic_order";
function Value<I extends integer>(a:I,digit:int64):I{Mark(digit);return a;}
function Base<B extends integer>(b:B,digit:int64):B{Mark(digit);return b;}
function Text(s:string,digit:int64):string{Mark(digit);return s;}
function Format<I extends integer,B extends integer>(a:I,b:B):string{return formatInteger(Value(a,1),Base(b,2));}
function Raw<I extends integer,B extends integer>(s:string,b:B,shape:I):I{return parseInteger<I>(Text(s,3),Base(b,4)).value;}
function Accepted<I extends integer,B extends integer>(s:string,b:B,shape:I):boolean{return parseInteger<I>(Text(s,5),Base(b,6)).ok;}
function Discard<I extends integer,B extends integer>(a:I,s:string,b:B):void{formatInteger(Value(a,1),Base(b,2));parseInteger<I>(Text(s,3),Base(b,4));}
function Observe(flag:boolean,x:int64,s:string,b:int64):{text:string,value:int8,ok:boolean}{if(flag){return {text:Format(int8(x),uint16(b)),value:Raw(s,int32(b),int8(0)),ok:Accepted(s,uint64(b),int8(0))};}return {text:"",value:int8(0),ok:false};}
function ObserveDiscard(flag:boolean,x:int64,s:string,b:int64):void{if(flag){Discard(int8(x),s,uint8(b));}}
function result():int64{return 42;}`

func genericIntegerTextEffectsModule(t *testing.T) kir.Module {
	t.Helper()
	data, err := generateCPPImport(t, genericIntegerTextEffectsSource, sourcecompiler.Options{Emit: "kir", CPPBindings: traceFixtureCatalog(t)})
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

func testGenericIntegerTextEffects(t *testing.T) {
	m := genericIntegerTextEffectsModule(t)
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
	fn := functions["Observe"]
	var h, input, want strings.Builder
	h.WriteString("\n#include <vector>\n")
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	h.WriteString(writer)
	h.WriteString(`static unsigned EffectHex(char c){return c<='9'?static_cast<unsigned>(c-'0'):static_cast<unsigned>(c-'a'+10);}
int main(){int flag;std::int64_t x,base;std::string hex;while(std::cin>>flag>>x>>base>>hex){std::string text;for(std::size_t i=1;i+1<hex.size();i+=2)text.push_back(static_cast<char>(EffectHex(hex[i])*16+EffectHex(hex[i+1])));variadic_order::trace_value=0;variadic_order::call_count=0;`)
	fmt.Fprintf(&h, "const auto v=%s(flag!=0,x,text,base);", fn.Symbol)
	for _, name := range []string{"text", "value", "ok"} {
		field, _, _ := kir.RecordFieldInfo(fn.Result, name)
		fmt.Fprintf(&h, "WriteValue(v.F%d);", field)
	}
	h.WriteString("WriteValue(variadic_order::trace());WriteValue(variadic_order::calls());variadic_order::trace_value=0;variadic_order::call_count=0;")
	fmt.Fprintf(&h, "%s(flag!=0,x,text,base);WriteValue(variadic_order::trace());std::cout<<variadic_order::calls()<<'\\n';}}", functions["ObserveDiscard"].Symbol)
	rows := []struct {
		x    int64
		text string
		base int
	}{{-128, "-80", 16}, {127, "80", 16}, {-1, "", 10}, {42, "+101010", 2}, {255, "1\x00", 10}, {128, "+-1", 36}, {0, "+000Z", 36}, {-32768, "-0", 10}}
	for _, row := range rows {
		for _, flag := range []bool{false, true} {
			fmt.Fprintln(&input, boolDigit(flag), row.x, row.base, collectionToken(row.text).token)
			if !flag {
				want.WriteString("h 0 0 0 0 0 0\n")
				continue
			}
			// Independent Go value/trace model; failed parsing still evaluates both operands.
			var trace, calls int64
			mark := func(d int64) { trace = trace*10 + d; calls++ }
			mark(1)
			a := int8(row.x)
			mark(2)
			formatted := strconv.FormatInt(int64(a), row.base)
			mark(3)
			text := row.text
			mark(4)
			ok, value := handwrittenIntegerTextParse(text, row.base, 8, true)
			mark(5)
			mark(6)
			fmt.Fprint(&want, collectionToken(formatted).token, " ", value, " ", boolDigit(ok), " ", trace, " ", calls, " ")
			trace, calls = 0, 0
			for _, d := range []int64{1, 2, 3, 4} {
				mark(d)
			}
			fmt.Fprintln(&want, trace, calls)
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("sixteen reached/unreached rows: formatting/parsing operands trace 123456 once, discarded conversions trace 1234 once, including parse failures; unreached branches make zero calls")
}
