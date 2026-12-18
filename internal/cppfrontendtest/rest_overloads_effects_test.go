package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"strings"
	"testing"
)

const restOverloadEffectsSource = `import cpp {Mark,Trace as ReadTrace} from "variadic_order";
function Text(digit:int64):string{Mark(digit);return formatInteger(digit)+"\0🐱owned-012345678901234567890";}
function Numbers():Array<int64>{Mark(3);return [3,4];}
function Words():Array<string>{Mark(3);return ["3\0🐱owned-012345678901234567890","4\0🐱owned-012345678901234567890"];}
function Pick(head:int64,...values:Array<int64>):Array<int64>{return [head,...values];}
function Pick(head:string,...values:Array<string>):Array<string>{return [head,...values];}
function Drop(...values:Array<int64>):void{}
function Drop(...values:Array<string>):void{}
function Observe(flag:boolean):{numberTrace:int64,textTrace:int64,numbers:Array<int64>,words:Array<string>}{let numbers:Array<int64>=[];if(flag){numbers=Pick(Mark(1),Mark(2),...Numbers());}const numberTrace=ReadTrace();let words:Array<string>=[];if(flag){words=Pick(Text(1),Text(2),...Words());}const textTrace=ReadTrace()%1000;Drop(...numbers);Drop(...words);return {numberTrace,textTrace,numbers,words};}
function result():int64{return Observe(true).numberTrace;}`

func restOverloadEffectsModule(t *testing.T) kir.Module {
	t.Helper()
	data, err := generateCPPImport(t, restOverloadEffectsSource, sourcecompiler.Options{Emit: "kir", CPPBindings: traceFixtureCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func testRestOverloadEffects(t *testing.T) {
	m := restOverloadEffectsModule(t)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	header, err := os.ReadFile("testdata/variadic_order.hpp")
	if err != nil {
		t.Fatal(err)
	}
	cpp = []byte(strings.ReplaceAll(string(cpp), `#include "variadic_order.hpp"`, strings.TrimPrefix(string(header), "#pragma once\n")))
	var fn kir.Function
	for _, f := range m.Functions {
		if f.Name == "Observe" {
			fn = f
		}
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h, input, want strings.Builder
	h.WriteString(writer)
	fmt.Fprintf(&h, "int main(){int flag;while(std::cin>>flag){variadic_order::trace_value=0;variadic_order::call_count=0;const auto value=%s(flag!=0);", fn.Symbol)
	for _, field := range []string{"numberTrace", "textTrace", "numbers", "words"} {
		i, typ, ok := kir.RecordFieldInfo(fn.Result, field)
		if !ok {
			t.Fatal(field)
		}
		method := "WriteValue"
		if _, ok := kir.DynamicArrayInfo(typ); ok {
			method = "WriteValues"
		}
		fmt.Fprintf(&h, "%s(value.F%d);", method, i)
	}
	h.WriteString("WriteValue(variadic_order::calls());std::cout<<'\\n';}}\n")
	for _, flag := range []bool{false, true, false, true} {
		fmt.Fprintln(&input, boolDigit(flag))
		n := int64(0)
		var numbers, words []collectionValue
		if flag {
			n = 123
			for i := int64(1); i <= 4; i++ {
				numbers = append(numbers, collectionToken(i))
				words = append(words, collectionToken(fmt.Sprintf("%d\x00🐱owned-012345678901234567890", i)))
			}
		}
		fmt.Fprint(&want, n, " ", n, " ")
		writeCollection(&want, numbers)
		writeCollection(&want, words)
		calls := int64(0)
		if flag {
			calls = 6
		}
		fmt.Fprint(&want, calls, " ")
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("int/string head, value and spread actuals record 123 exactly once; unreached calls record zero and retain empty arrays")
}
