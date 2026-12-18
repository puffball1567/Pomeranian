package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

const arrayMethodCallbackShapes = `type Packet={words:Array<string>;callback:(n:int64)=>int64};
function Inc(n:int64):int64{return n+1;}
function Pass<P,T>(this:Array<T>,v:T):T{return v;}
function Mutate(this:[2]int64,v:int64):int64{this[0]+=v;return this[0]-this[1];}
class Helper{tag:string;
 Echo<T>(v:T):T{return v;}
 Bias(v:int64):int64{return v+len(this.tag);}
 Pick(a:uint8,v:int64):uint8{return a+uint8(v);}
 Pick(a:uint64,v:int64):uint64{return a+uint64(v);}
 Gather<T extends comparable>(a:Array<T>,v:T):Array<T>{return append(a,v);}
 Pair<T>(v:T):[2]T{return [v,v];}
 Default<P,T=uint8>(v:T):T{return v;}}
function result():int64{
 const helper=new Helper("owned-012345678901234567890\0🐱");const original:Packet={words:[helper.tag],callback:Inc};const xs:Array<Packet>=[original];let copied=map(xs,helper.Echo);let row=arrayRead(copied,0).value;row.words=arrayWrite(row.words,0,"changed").value;copied=arrayWrite(copied,0,row).value;
 const values:Array<int64>=[1,2,3];const low=reduce(values,helper.Pick,uint8(250));const highSeed:uint64=uint64(-3);const high=reduceRight(values,helper.Pick,highSeed);const gathered=reduce(values,helper.Gather,[]);
 const biased=map(values,helper.Bias);const pass=map(values,values.Pass<int8>);const pairs=flatMap(values,helper.Pair);
 const receiver:[2]int64=[10,1];const mutated=map(values,receiver.Mutate);const fixed:[2]int64=[7,14];const fixedCopy=map(fixed,helper.Echo);const empty:[0]string=[];const nothing=map(empty,helper.Echo);
 const field={Echo:Inc};const fields=map(fixed,field.Echo);const bytes:Array<uint8>=[0,255];const frozen=map(bytes,helper.Default<int8>);
 if(arrayRead(original.words,0).value!=helper.tag||arrayRead(arrayRead(xs,0).value.words,0).value!=helper.tag||arrayRead(arrayRead(copied,0).value.words,0).value!="changed"||arrayRead(biased,0).value!=1+len(helper.tag)||low!=0||high!=3||arrayRead(gathered,2).value!=3||arrayRead(pass,2).value!=3||len(pairs)!=6||receiver[0]!=10||arrayRead(mutated,0).value!=10||arrayRead(mutated,2).value!=12||fixedCopy[1]!=14||len(nothing)!=0||fields[0]!=8||fields[1]!=15||arrayRead(frozen,1).value!=255){return -1;}
 return original.callback(41);
}`
const arrayMethodCallbackEffects = `function Mark(n:int64):int64{return n;}function Reset():void{}function Trace():uint64{return 0;}
function Source():Array<int64>{Mark(1);return [2,3,4];}function Empty():Array<int64>{Mark(1);return [];}function Seed():int64{return Mark(3);}function DefaultIndex():int64{return Mark(9);}
class Hook{tag:int64;Fold(a:int64,v:int64,i:int64=DefaultIndex()):int64{Mark(this.tag);return a;}Fold(a:string,v:string):string{return a;}Echo<T>(v:T):T{Mark(this.tag+1);return v;}Visit(v:int64):void{Mark(this.tag+3);}}
function Receiver():Hook{Mark(2);return new Hook(4);}
function Observe():[7]uint64{Reset();const a=reduce(Source(),Receiver().Fold,Seed());const first=Trace();const b=reduceRight(Source(),Receiver().Fold,Seed());const second=Trace();forEach(Source(),Receiver().Visit);const third=Trace();const c=map(Source(),Receiver().Echo);const fourth=Trace();Reset();const empty=map(Empty(),Receiver().Echo);const fifth=Trace();Reset();const last=reduce(Empty(),Receiver().Fold,Seed());return [first,second,third,fourth,fifth,Trace(),uint64(a+b+c.length+empty.length+last)];}function result():int64{return 42;}`

func TestCPPFrontendArrayMethodCallbacksShapes(t *testing.T) {
	cpp, err := generateCPPImport(t, arrayMethodCallbackShapes, sourcecompiler.Options{Emit: "cpp", Executable: true})
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
func TestCPPFrontendArrayMethodCallbacksEffects(t *testing.T) {
	cpp, names := dynamicAlgorithmTraceCPP(t, arrayMethodCallbackEffects)
	h := fmt.Sprintf("\n#include <iostream>\nint main(){for(auto v:%s())std::cout<<v<<' ';std::cout<<'\\n';}", names["Observe"])
	var trace uint64
	mark := func(n uint64) { trace = trace*10 + n }
	values := []int64{2, 3, 4}
	mark(1)
	mark(2)
	mark(3)
	a := handwrittenCallbackFold(values, int64(3), false, func(a int64, _ int64, _ int) int64 { mark(4); return a })
	first := trace
	mark(1)
	mark(2)
	mark(3)
	b := handwrittenCallbackFold(values, int64(3), true, func(a int64, _ int64, _ int) int64 { mark(4); return a })
	second := trace
	mark(1)
	mark(2)
	for range values {
		mark(7)
	}
	third := trace
	mark(1)
	mark(2)
	c := handwrittenCallbackMap(values, func(v int64, _ int) int64 { mark(5); return v })
	fourth := trace
	trace = 0
	mark(1)
	mark(2)
	empty := handwrittenCallbackMap([]int64{}, func(v int64, _ int) int64 { mark(5); return v })
	fifth := trace
	trace = 0
	mark(1)
	mark(2)
	mark(3)
	last := handwrittenCallbackFold([]int64{}, int64(3), false, func(a int64, _ int64, _ int) int64 { mark(4); return a })
	var want strings.Builder
	for _, v := range []uint64{first, second, third, fourth, fifth, trace, uint64(a + b + int64(len(c)+len(empty)) + last)} {
		fmt.Fprint(&want, v, " ")
	}
	want.WriteByte('\n')
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, []byte(h)...)), "", want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendArrayMethodCallbacksCLI(t *testing.T) {
	var out, diag bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/array-method-callbacks.kirsrc"}, nil, &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}
