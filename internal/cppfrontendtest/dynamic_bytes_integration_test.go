package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func TestCPPFrontendDynamicBytesEffects(t *testing.T) {
	const source = `function Mark(n:int64):int64{return n;}function Reset():void{}function Trace():uint64{return 0;}
function Text():string{Mark(1);return "\0\xff🐱";}function Bytes():Array<uint8>{Mark(2);return [0,255,128];}
function Observe():[7]uint64{Reset();const bytes=stringToBytes(Text());const first=Trace();const text=stringFromBytes(Bytes());const second=Trace();stringToBytes(Text());stringFromBytes(Bytes());return [first,second,Trace(),uint64(len(bytes)),uint64(len(text)),uint64(arrayRead(bytes,1).value),uint64(text[2])];}function result():int64{return 42;}`
	cpp, names := dynamicAlgorithmTraceCPP(t, source)
	h := fmt.Sprintf("\n#include <iostream>\nint main(){for(auto v:%s())std::cout<<v<<' ';std::cout<<'\\n';}", names["Observe"])
	var trace uint64
	mark := func(n uint64) { trace = trace*10 + n }
	mark(1)
	raw := []byte("\x00\xff🐱")
	first := trace
	mark(2)
	text := string([]byte{0, 255, 128})
	second := trace
	mark(1)
	mark(2)
	var want strings.Builder
	for _, v := range []uint64{first, second, trace, uint64(len(raw)), uint64(len(text)), uint64(raw[1]), uint64(text[2])} {
		fmt.Fprint(&want, v, " ")
	}
	want.WriteByte('\n')
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, []byte(h)...)), "", want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendDynamicBytesShapes(t *testing.T) {
	const source = `type Packet={bytes:Array<uint8>;text:string};
function Encode(s:string):Array<uint8>{return stringToBytes(s);}function Decode(xs:Array<uint8>):string{return stringFromBytes(xs);}
class Codec{static Encode(s:string):Array<uint8>{return stringToBytes(s);}Decode(xs:Array<uint8>):string{return stringFromBytes(xs);}}
function result():int64{const text="\0\xff🐱owned-012345678901234567890";
 const values:Array<string>=[text,""];const chunks=map(values,Encode);const back=map(chunks,Decode);
 const packet:Packet={bytes:Codec.Encode(text),text:text};let changed=packet;changed.bytes=arrayWrite(changed.bytes,0,42).value;
 const codec=new Codec();let boxed=box(uint8(17));const snapshot=boxRead(boxed);const viewed=stringFromBytes(append(packet.bytes,snapshot));boxWrite(boxed,uint8(43));
 const fixed:[3]uint8=stringToBytes<3>(stringFromBytes(stringToBytes("\0\xff\x80")));
 if(arrayRead(back,0).value!=text||arrayRead(back,1).value!=""||codec.Decode(packet.bytes)!=text||viewed!=text+"\x11"||boxRead(boxed)!=43||fixed[0]!=0||fixed[1]!=255||fixed[2]!=128){return -1;}
 const empty:Array<uint8>=stringToBytes("");if(stringFromBytes(empty)!=""){return -2;}return int64(arrayRead(changed.bytes,0).value);
}`
	cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Executable: true})
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendDynamicBytesCLI(t *testing.T) {
	var out, diag bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/dynamic-string-bytes.kirsrc"}, nil, &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}
