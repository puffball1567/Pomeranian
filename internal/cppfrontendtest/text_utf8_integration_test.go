package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
	"unicode/utf8"
)

const textUTF8Shapes = `import {decodeUtf8,encodeUtf8,isValidUtf8,countUtf8CodePoints} from "std/text";
function Identity<T>(v:T):T{return v;}
function result():int64{const s="A\0🐱日本語�";const original=decodeUtf8(s);let changed=Identity(original);changed.value=arrayWrite(changed.value,0,uint32(66)).value;
 const fixed:[4]uint32=[0,0x7f,0xfffd,0x10ffff];const e=fixed.encodeUtf8();const back=e.value.decodeUtf8();const zero:[0]uint32=[];const empty=zero.encodeUtf8();const literal=encodeUtf8([0,0x10ffff]);
 const decode:(s:string)=>{ok:boolean,value:Array<uint32>}=decodeUtf8;const records:Array<{ok:boolean,value:Array<uint32>}>=[original,decode("bad\xff")];const lens=map(records,(r:{ok:boolean,value:Array<uint32>}):int64=>r.value.length);
 if(!isValidUtf8(s)||!original.ok||arrayRead(original.value,0).value!=65||arrayRead(changed.value,0).value!=66||!e.ok||!back.ok||back.value.length!=4||arrayRead(back.value,3).value!=0x10ffff||!empty.ok||empty.value.length!=0||!literal.ok||arrayRead(lens,1).value!=0||countUtf8CodePoints(s).value!=7||s.length<=7){return -1;}
 const bad:[3]uint32=[65,0xd800,66];const rejected=bad.encodeUtf8();if(rejected.ok||rejected.value!=""){return -2;}return 42;}`
const textUTF8Effects = `function Mark(n:int64):int64{return n;}function Reset():void{}function Trace():uint64{return 0;}
function Text():string{Mark(1);return "A🐱";}function Points():Array<uint32>{Mark(2);return [0,0x10ffff];}
function Observe():[5]uint64{Reset();const d=Text().decodeUtf8();const c=Text().countUtf8CodePoints();const v=Text().isValidUtf8();const e=Points().encodeUtf8();Text().decodeUtf8();Points().encodeUtf8();return [Trace(),uint64(d.value.length),uint64(c.value),v?uint64(1):uint64(0),uint64(e.value.length)];}function result():int64{return 42;}`

func TestCPPFrontendTextUTF8Shapes(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": textUTF8Shapes}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
func TestCPPFrontendTextUTF8Effects(t *testing.T) {
	cpp, names := dynamicAlgorithmTraceCPP(t, textUTF8Effects)
	h := fmt.Sprintf("\n#include <iostream>\nint main(){for(auto v:%s())std::cout<<v<<' ';std::cout<<'\\n';}", names["Observe"])
	var trace uint64
	mark := func(n uint64) { trace = trace*10 + n }
	text := func() string { mark(1); return "A🐱" }
	points := func() []uint32 { mark(2); return []uint32{0, 0x10ffff} }
	_, d := goUTF8Decode(text())
	c := utf8.RuneCountInString(text())
	v := utf8.ValidString(text())
	_, e := goUTF8Encode(points())
	goUTF8Decode(text())
	goUTF8Encode(points())
	flag := 0
	if v {
		flag = 1
	}
	want := fmt.Sprint(trace, " ", len(d), " ", c, " ", flag, " ", len(e), " \n")
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, []byte(h)...)), "", want, []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendTextUTF8CLI(t *testing.T) {
	var out, diag bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/text-utf8.kirsrc"}, nil, &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}
