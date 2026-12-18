package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

const arrayCallbackOverloadsShapes = `type Callback=(n:int64)=>int64;
type Packet={words:Array<string>;callback:Callback};
function Inc(n:int64):int64{return n+1;}
function Clone(v:Packet):Packet{return v;}function Clone(v:int64):int64{return v;}function Clone(v:Callback):Callback{return v;}
function Select(a:uint8,v:int64):uint8{return a+uint8(v);}function Select(a:uint64,v:int64):uint64{return a+uint64(v);}
function Collect(a:Array<int64>,v:int64):Array<int64>{return append(a,v);}function Collect(a:Array<string>,v:string):Array<string>{return append(a,v);}
function Narrow(a:uint8,v:string):uint8{return a;}function Narrow(a:int64,v:boolean):int64{return a;}
function First(v:int64):int64{return v;}function First(v:int64,i:int64):int64{return v+i;}
class Helpers{marker:int64;static Prefix<P,T>(v:T):T{return v;}static Default<P,T=uint8>(v:T):T{return v;}}
function result():int64{
 const original:Packet={words:["owned-012345678901234567890\0🐱"],callback:Inc};const xs:Array<Packet>=[original];let changed=map(xs,Clone);let row=arrayRead(changed,0).value;row.words=arrayWrite(row.words,0,"changed").value;changed=arrayWrite(changed,0,row).value;
 const values:Array<int64>=[1,2,3];const low=reduce(values,Select,uint8(250));const high=reduceRight(values,Select,uint64(-3));const collected=reduce(values,Collect,[]);
 const texts:Array<string>=["owned",""];const narrow=reduce(texts,Narrow,255);const empty:[0]string=[];const noValues=map(empty,Helpers.Prefix<int8>);
 const known:Callback=First;const exact=map(values,known);const fs:Array<Callback>=[Inc];const funcs=map(fs,Clone);const selected=map(values,Helpers.Prefix<int8>);
 const bytes:Array<uint8>=[0,255];const frozen=map(bytes,Helpers.Default<int8>);
 if(arrayRead(original.words,0).value!="owned-012345678901234567890\0🐱"||arrayRead(arrayRead(xs,0).value.words,0).value!="owned-012345678901234567890\0🐱"||arrayRead(arrayRead(changed,0).value.words,0).value!="changed"||low!=0||high!=3||arrayRead(collected,2).value!=3||narrow!=255||len(noValues)!=0||arrayRead(exact,2).value!=3||arrayRead(selected,0).value!=1||arrayRead(frozen,1).value!=255){return -1;}
 return arrayRead(funcs,0).value(41);
}`
const arrayCallbackOverloadsEffects = `function Mark(n:int64):int64{return n;}function Reset():void{}function Trace():uint64{return 0;}
function Source():Array<int64>{Mark(1);return [2,3,4];}function Seed():int64{return Mark(3);}function Index():int64{return Mark(9);}
function Step(a:int64,v:int64,i:int64=Index()):int64{Mark(4);return a;}function Step(a:string,v:string):string{return a;}
function Visit(v:int64):void{Mark(7);}function Visit(v:string):void{Mark(8);}
class Hooks{marker:int64;static get handler():(a:int64,v:int64,i:int64)=>int64{Mark(2);return Step;}static Keep<T>(v:T):T{Mark(5);return v;}}
function Observe():[5]uint64{Reset();const a=reduce(Source(),Step,Seed());const first=Trace();const b=reduceRight(Source(),Hooks.handler??Step,Seed());const second=Trace();forEach(Source(),Visit);const third=Trace();const c=map(Source(),Hooks.Keep);return [first,second,third,Trace(),uint64(a+b+c.length)];}function result():int64{return 42;}`

func TestCPPFrontendArrayCallbackOverloadsShapes(t *testing.T) {
	cpp, err := generateCPPImport(t, arrayCallbackOverloadsShapes, sourcecompiler.Options{Emit: "cpp", Executable: true})
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
func TestCPPFrontendArrayCallbackOverloadsEffects(t *testing.T) {
	cpp, names := dynamicAlgorithmTraceCPP(t, arrayCallbackOverloadsEffects)
	h := fmt.Sprintf("\n#include <iostream>\nint main(){for(auto v:%s())std::cout<<v<<' ';std::cout<<'\\n';}", names["Observe"])
	var trace uint64
	mark := func(n uint64) { trace = trace*10 + n }
	values := []int64{2, 3, 4}
	mark(1)
	mark(3)
	a := handwrittenCallbackFold(values, int64(3), false, func(a int64, _ int64, _ int) int64 { mark(4); return a })
	first := trace
	mark(1)
	mark(2)
	mark(3)
	b := handwrittenCallbackFold(values, int64(3), true, func(a int64, _ int64, _ int) int64 { mark(4); return a })
	second := trace
	mark(1)
	for range values {
		mark(7)
	}
	third := trace
	mark(1)
	c := handwrittenCallbackMap(values, func(v int64, _ int) int64 { mark(5); return v })
	var want strings.Builder
	for _, v := range []uint64{first, second, third, trace, uint64(a + b + int64(len(c)))} {
		fmt.Fprint(&want, v, " ")
	}
	want.WriteByte('\n')
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, []byte(h)...)), "", want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendArrayCallbackOverloadsCLI(t *testing.T) {
	var out, diag bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/array-callback-overloads.kirsrc"}, nil, &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}
