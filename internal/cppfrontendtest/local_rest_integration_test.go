package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"strings"
	"testing"
)

func TestCPPFrontendLocalRestCLI(t *testing.T) {
	var out, diag bytes.Buffer
	err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/local-rest-arrows.kirsrc"}, nil, &out, &diag)
	if err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}
func TestCPPFrontendLocalRestEffects(t *testing.T) {
	source := `function Mark(n:int64):int64{return n;}function Reset():void{}function Trace():uint64{return 0;}
function Input():Array<int64>{return [Mark(3),Mark(4)];}function Empty():Array<int64>{Mark(6);return [];}
function Observe():[10]uint64{
 Reset();const saved=Mark(1);const extra=Mark(2);
 const f=(head:int64=Mark(5),...tail:Array<int64>):Array<int64>=>[saved,extra,head,...tail];const alias=f;
 const first=alias();const omitted=Trace();const second=alias(Mark(7),...Input(),...Empty());const supplied=Trace();
 alias?.(Mark(8),...Empty());const optional=Trace();
 ((head:int64=Mark(9),...tail:Array<int64>):Array<int64>=>[saved,extra,head,...tail])?.();
 return [omitted,supplied,optional,Trace(),uint64(first.length),uint64(arrayRead(first,2).value),uint64(second.length),uint64(arrayRead(second,2).value),uint64(arrayRead(second,3).value),uint64(arrayRead(second,4).value)];}
function result():int64{return 42;}`
	cpp, names := dynamicAlgorithmTraceCPP(t, source)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){for(auto v:%s())std::cout<<v<<' ';std::cout<<'\\n';}", names["Observe"])
	var trace uint64
	mark := func(v int64) int64 { trace = trace*10 + uint64(v); return v }
	saved, extra := mark(1), mark(2)
	pack := func(head int64, values ...int64) []int64 { return append([]int64{saved, extra, head}, values...) }
	first := pack(mark(5))
	omitted := trace
	head := mark(7)
	values := []int64{mark(3), mark(4)}
	mark(6)
	second := pack(head, values...)
	supplied := trace
	mark(8)
	mark(6)
	optional := trace
	mark(9)
	var want strings.Builder
	for _, v := range []uint64{omitted, supplied, optional, trace, uint64(len(first)), uint64(first[2]), uint64(len(second)), uint64(second[2]), uint64(second[3]), uint64(second[4])} {
		fmt.Fprint(&want, v, " ")
	}
	want.WriteByte('\n')

	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, []byte(harness)...)), "", want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendLocalRestLegacy(t *testing.T) {
	TestCPPFrontendVariadicsRejections(t)
	TestCPPFrontendRestArrowsRejections(t)
	TestCPPFrontendModuleArrowsRejections(t)
	testGenericRestRejections(t)
	testGenericArrowsRejections(t)
	testModuleGenericTransport(t)
}
