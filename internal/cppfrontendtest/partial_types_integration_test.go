package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func TestCPPFrontendPartialTypesEffects(t *testing.T) {
	const source = `function Mark(n:int64):int64{return n;}function Reset():void{}function Trace():uint64{return 0;}
function Echo<P,V>(head:P,value:V):V{Mark(3);return value;}function Gather<P,V>(head:P,...values:Array<V>):Array<V>{Mark(6);return values;}function Touch<P,V>(head:P,value:V):void{Mark(9);}
function Values():[2]int64{Mark(5);return [Mark(4),Mark(2)];}
function Observe():[7]uint64{Reset();const value=Echo<int8>(int8(Mark(1)),Mark(2));const first=Trace();const values=Gather<int8>(int8(Mark(4)),...Values());const second=Trace();Touch<int8>?.(int8(Mark(7)),Mark(8));return [first,second,Trace(),uint64(value),uint64(len(values)),uint64(arrayRead(values,0).value),uint64(arrayRead(values,1).value)];}function result():int64{return 42;}`
	cpp, names := dynamicAlgorithmTraceCPP(t, source)
	h := fmt.Sprintf("\n#include <iostream>\nint main(){for(auto v:%s())std::cout<<v<<' ';std::cout<<'\\n';}", names["Observe"])
	var trace uint64
	mark := func(n int64) int64 { trace = trace*10 + uint64(n); return n }
	value := handwrittenPartialPick[int8](int8(mark(1)), mark(2))
	mark(3)
	first := trace
	mark(4)
	mark(5)
	values := [2]int64{mark(4), mark(2)}
	mark(6)
	second := trace
	mark(7)
	mark(8)
	mark(9)
	var want strings.Builder
	for _, v := range []uint64{first, second, trace, uint64(value), uint64(len(values)), uint64(values[0]), uint64(values[1])} {
		fmt.Fprint(&want, v, " ")
	}
	want.WriteByte('\n')
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, []byte(h)...)), "", want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendPartialTypesShapes(t *testing.T) {
	const source = `type Packet={words:Array<string>;callback:(v:int64)=>int64};
function Pass<P,V>(head:P,value:V):V{return value;}function Last<P,V>(value:V):V{return value;}
function Empty<P,V>():Array<V>{return [];}function Fixed<P,V>(head:P,values:[2]P,value:V):[2]P{return values;}
function Copy<P,V>(this:Array<V>):Array<V>{return this;}
function Inc(v:int64):int64{return v+1;}
function result():int64{const text="\0🐱owned-012345678901234567890";const original:Packet={words:[text],callback:Inc};let changed=Pass<int8>(7,original);changed.words=arrayWrite(changed.words,0,"changed").value;
 const fn:(value:Packet)=>Packet=Last<int8>;const values:Array<Packet>=[original];const copies=map(values,fn);const bound=values.Copy<int8>;let local=bound();local=arrayWrite(local,0,changed).value;
 const empty:()=>Array<uint8>=Empty<int8>;const fixed=Fixed<uint8>(7,[0,255],original);
 if(arrayRead(original.words,0).value!=text||arrayRead(arrayRead(copies,0).value.words,0).value!=text||arrayRead(arrayRead(bound(),0).value.words,0).value!=text||fixed[0]!=0||fixed[1]!=255||len(empty())!=0){return -1;}
 return original.callback(41);}`
	cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Executable: true})
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendPartialTypesCLI(t *testing.T) {
	var out, diag bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/partial-type-inference.kirsrc"}, nil, &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}

func TestCPPFrontendPartialTypesPrefix(t *testing.T) {
	const source = `function Keep<A,B extends unsignedInteger,C>(first:A,second:B,value:C):C{return value;}
function Typed<X,Y extends unsignedInteger>(head:X,value:Y):Y{return value;}
function result():int64{const value=Keep<string,uint16>("owned-prefix-012345678901234567890",65535,int64(42));const fn:(first:string,second:uint16,value:int64)=>int64=Keep<string,uint16>;
 if(Typed<string>("owned-prefix-012345678901234567890",uint16(42))!=42){return -1;}return fn("owned-prefix-012345678901234567890",65535,value);}`
	cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Executable: true})
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintln(handwrittenPartialPrefix[string, uint16]("owned-prefix-012345678901234567890", 65535, int64(42)))
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", want, []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendPartialTypesAlgorithms(t *testing.T) {
	t.Run("Values", testDynamicAlgorithmsDifferential)
	t.Run("Effects", testDynamicAlgorithmsEffects)
}
