package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func TestCPPFrontendFixedRestCLI(t *testing.T) {
	var out, diag bytes.Buffer
	err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/inferred-fixed-rest.kirsrc"}, nil, &out, &diag)
	if err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}
func TestCPPFrontendFixedRestEffects(t *testing.T) {
	source := `function Mark(n:int64):int64{return n;}function Reset():void{}function Trace():uint64{return 0;}
function Values():[2]int64{return [Mark(2),Mark(3)];}function Empty():[0]int64{Mark(4);return [];}
function Gather<T=string>(...xs:Array<T>):Array<T>{return xs;}
function Dispatch(...xs:Array<int64>):int64{Mark(6);return len(xs);}function Dispatch(...xs:Array<string>):int64{Mark(7);return len(xs);}
class Utility{static Count(...xs:Array<int64>):int64{Mark(8);return len(xs);}static Count(...xs:Array<string>):int64{Mark(9);return len(xs);}}
function Observe():[9]uint64{
 Reset();const xs=Gather(...Empty(),Mark(1),...Values());const packed=Trace();const n=Dispatch(...Empty());const selected=Trace();const m=Utility.Count(...Values());
 return [packed,selected,Trace(),uint64(xs.length),uint64(arrayRead(xs,0).value),uint64(arrayRead(xs,1).value),uint64(arrayRead(xs,2).value),uint64(n),uint64(m)];}
function result():int64{return 42;}`
	cpp, names := dynamicAlgorithmTraceCPP(t, source)
	h := fmt.Sprintf("\n#include <iostream>\nint main(){for(auto v:%s())std::cout<<v<<' ';std::cout<<'\\n';}", names["Observe"])
	var trace uint64
	mark := func(v int64) int64 { trace = trace*10 + uint64(v); return v }
	mark(4)
	xs := []int64{mark(1), mark(2), mark(3)}
	packed := trace
	mark(4)
	mark(6)
	selected := trace
	values := []int64{mark(2), mark(3)}
	mark(8)
	var want strings.Builder
	for _, v := range []uint64{packed, selected, trace, uint64(len(xs)), uint64(xs[0]), uint64(xs[1]), uint64(xs[2]), 0, uint64(len(values))} {
		fmt.Fprint(&want, v, " ")
	}
	want.WriteByte('\n')
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, []byte(h)...)), "", want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendFixedRestShapes(t *testing.T) {
	const source = `type Packet={values:Array<string>,tag:boolean};function Gather<T>(...xs:Array<T>):Array<T>{return xs;}function Inc(v:int64):int64{return v+1;}function Twice(v:int64):int64{return v*2;}
function result():int64{
 const words:[2]string=["a\0🐱","owned-012345678901234567890"];const pairs:[2][2]string=[words,words];const tables=Gather(...pairs);let local=arrayRead(tables,0).value;local[0]="changed";
 const packets:[2]Packet=[{values:[words[0]],tag:true},{values:[words[1]],tag:false}];const rows=Gather(...packets);let changed=arrayRead(rows,0).value;changed.values=arrayWrite(changed.values,0,"modified").value;
 const functions:[2](v:int64)=>int64=[Inc,Twice];const calls=Gather(...functions);const empty:[0](v:int64)=>int64=[];const missing=Gather(...empty);
 if(arrayRead(tables,0).value[0]!=words[0]||arrayRead(arrayRead(rows,0).value.values,0).value!=words[0]){return -1;}
 const first=(arrayRead(calls,0).value??Inc)(20);const second=(arrayRead(calls,1).value??Twice)(10);return first+second+len(missing)+1;
}`
	cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Executable: true})
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendFixedRestLegacy(t *testing.T) {
	TestCPPFrontendRestArrowsRejections(t)
	TestCPPFrontendLocalRestRejections(t)
	TestCPPFrontendVariadicsRejections(t)
	testGenericRestRejections(t)
	testRestOverloadRejections(t)
}
