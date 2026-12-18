package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func TestCPPFrontendArrayCallbackInferenceCLI(t *testing.T) {
	var out, diagnostic bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/array-callback-inference.kirsrc"}, nil, &out, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}

const arrayCallbackInferenceShapes = `type Packet={words:Array<string>;callback:(v:int64)=>int64};
function Identity<T>(v:T):T{return v;}function Inc(v:int64):int64{return v+1;}
function Gather<T extends comparable>(a:Array<T>,v:T):Array<T>{return append(a,v);}
function Forward<T extends comparable>(xs:Array<T>):Array<T>{return map(xs,Identity);}
function Fold<T>(a:T,v:T):T{return v;}
function Indexed<I extends integer>(v:int64,i:I):int64{return v+int64(i);}
function Empty<T,U=string>(v:T):Array<U>{return [];}
function Odd<T>(v:T,i:int64):boolean{return i%2!=0;}
function DefaultSeed<T,A=uint8>(a:A,v:T):A{return a;}
function result():int64{
 const original:Packet={words:["owned-012345678901234567890\0🐱"],callback:Inc};const xs:Array<Packet>=[original];let copies=xs.map(Identity);let changed=arrayRead(copies,0).value;changed.words=arrayWrite(changed.words,0,"changed").value;copies=arrayWrite(copies,0,changed).value;
 const seed:Array<int64>=[40,41,42];const mapped=Forward(seed);const gathered=reduce(seed,Gather,[]);const indexed=map(seed,Indexed);
 const offset=7;const captured=(v:int64):int64=>offset;const captures=map(seed,captured);
 const empty=map(seed,Empty);const zero:[0]int64=[];const fixed=map(zero,Identity);const found=find(seed,Odd);const last=findLast(seed,Odd);const absent=find(zero,Odd);const narrow:Array<uint8>=[0,255];const chosen=reduce(narrow,Fold,7);const defaultSeed=reduce(seed,DefaultSeed,int64(300));
 if(arrayRead(original.words,0).value!="owned-012345678901234567890\0🐱"||arrayRead(arrayRead(xs,0).value.words,0).value!="owned-012345678901234567890\0🐱"||arrayRead(arrayRead(copies,0).value.words,0).value!="changed"||arrayRead(gathered,2).value!=42||arrayRead(indexed,2).value!=44||arrayRead(captures,0).value!=7||len(arrayRead(empty,0).value)!=0||len(fixed)!=0||chosen!=255||defaultSeed!=300||!found.ok||found.value!=41||!last.ok||last.value!=41||absent.ok){return -1;}
 return original.callback(arrayRead(mapped,1).value);
}`

func TestCPPFrontendArrayCallbackInferenceShapes(t *testing.T) {
	cpp, err := generateCPPImport(t, arrayCallbackInferenceShapes, sourcecompiler.Options{Emit: "cpp", Executable: true})
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
func TestCPPFrontendArrayCallbackInferenceEffects(t *testing.T) {
	const source = `function Mark(n:int64):int64{return n;}function Reset():void{}function Trace():uint64{return 0;}
function Source():Array<int64>{Mark(1);return [2,3,4];}function Seed():int64{return Mark(5);}
function Fold<A extends integer,T extends integer>(a:A,v:T,i:int64):A{Mark(6);return a;}
function Visit<T>(v:T):void{Mark(7);}function Transform<T>(v:T):T{Mark(8);return v;}
function Observe():[5]uint64{Reset();const a=reduce(Source(),Fold,Seed());const first=Trace();const b=reduceRight(Source(),Fold,Seed());const second=Trace();forEach(Source(),Visit);const third=Trace();const c=map(Source(),Transform);return [first,second,third,Trace(),uint64(a+b+c.length)];}function result():int64{return 42;}`
	cpp, names := dynamicAlgorithmTraceCPP(t, source)
	h := fmt.Sprintf("\n#include <iostream>\nint main(){for(auto v:%s())std::cout<<v<<' ';std::cout<<'\\n';}", names["Observe"])
	var trace uint64
	mark := func(n uint64) { trace = trace*10 + n }
	values := []int64{2, 3, 4}
	mark(1)
	mark(5)
	a := handwrittenCallbackFold(values, int64(5), false, func(a int64, _ int64, _ int) int64 { mark(6); return a })
	first := trace
	mark(1)
	mark(5)
	b := handwrittenCallbackFold(values, int64(5), true, func(a int64, _ int64, _ int) int64 { mark(6); return a })
	second := trace
	mark(1)
	for range values {
		mark(7)
	}
	third := trace
	mark(1)
	c := handwrittenCallbackMap(values, func(v int64, _ int) int64 { mark(8); return v })
	want := fmt.Sprintln(first, second, third, trace, uint64(a+b+int64(len(c))))
	want = want[:len(want)-1] + " \n"
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, []byte(h)...)), "", want, []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
