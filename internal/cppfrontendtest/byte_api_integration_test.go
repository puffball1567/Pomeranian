package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func TestCPPFrontendByteAPIEffects(t *testing.T) {
	const s = `import {toBytes,fromBytes} from "std/text";
function Mark(n:int64):int64{return n;}function Reset():void{}function Trace():uint64{return 0;}
function Text():string{Mark(1);return "\0\xff🐱";}function Bytes():Array<uint8>{Mark(2);return [0,255,128];}
function Observe():[8]uint64{Reset();const a=Text().toBytes();const first=Trace();const b=Bytes().toByteString();const second=Trace();const c=toBytes(Text());const d=fromBytes(Bytes());Text().toBytes();Bytes().toByteString();return [first,second,Trace(),uint64(len(a)),uint64(len(b)),uint64(len(c)),uint64(len(d)),uint64(b[2])];}function result():int64{return 42;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": s}, "main.kirsrc", sourcecompiler.Options{})
	cpp, names := dynamicAlgorithmTraceModuleCPP(t, m)
	h := fmt.Sprintf("\n#include <iostream>\nint main(){for(auto v:%s())std::cout<<v<<' ';std::cout<<'\\n';}", names["Observe"])
	var trace uint64
	mark := func(v uint64) { trace = trace*10 + v }
	mark(1)
	a := []byte("\x00\xff🐱")
	first := trace
	mark(2)
	b := string([]byte{0, 255, 128})
	second := trace
	mark(1)
	c := []byte("\x00\xff🐱")
	mark(2)
	d := string([]byte{0, 255, 128})
	mark(1)
	mark(2)
	var want strings.Builder
	for _, v := range []uint64{first, second, trace, uint64(len(a)), uint64(len(b)), uint64(len(c)), uint64(len(d)), uint64(b[2])} {
		fmt.Fprint(&want, v, " ")
	}
	want.WriteByte('\n')
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, []byte(h)...)), "", want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendByteAPIComposition(t *testing.T) {
	const s = `import {toBytes,fromBytes} from "std/text";
type Codec={encode:(v:string)=>Array<uint8>;decode:(v:Array<uint8>)=>string};
function result():int64{const text="\0\xff🐱owned-012345678901234567890";const codec:Codec={encode:toBytes,decode:fromBytes};
 const values:Array<string>=[text,""];const chunks=map(values,toBytes);const back=map(chunks,fromBytes);
 const saved=toBytes;const alias=saved;const run=(v:string):Array<uint8>=>alias(v);const bytes=run(text);let changed=codec.encode(text);changed=arrayWrite(changed,0,42).value;
 const empty:[0]uint8=[];
 if(bytes.toByteString()!=text||codec.decode(bytes)!=text||arrayRead(back,0).value!=text||arrayRead(back,1).value!=""||empty.toByteString()!=""){return -1;}
 {const toBytes=7;if("x".toBytes().length!=1||toBytes!=7){return -2;}}return int64(arrayRead(changed,0).value);}`
	cpp, err := byteAPICPP(t, s, sourcecompiler.Options{Executable: true})
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendByteAPIExtensions(t *testing.T) {
	const s = `function toBytes(this:string):Array<uint8>{return [42];}function toByteString(this:Array<uint8>):string{return "extension";}
function Custom():Array<uint8>{return [42];}
function result():int64{const a="not intrinsic".toBytes();const record={toBytes:Custom};if(a.toByteString()!="extension"){return -1;}return int64(arrayRead(record.toBytes(),0).value);}`
	cpp, err := byteAPICPP(t, s, sourcecompiler.Options{Executable: true})
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}
func TestCPPFrontendByteAPICLI(t *testing.T) {
	var out, diag bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/byte-api.kirsrc"}, nil, &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}
