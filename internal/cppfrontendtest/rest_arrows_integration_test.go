package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func TestCPPFrontendRestArrowsCLI(t *testing.T) {
	var out, diag bytes.Buffer
	err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/module-rest-arrows.kirsrc"}, nil, &out, &diag)
	if err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}
func TestCPPFrontendRestArrowsEquivalentIR(t *testing.T) {
	for _, pair := range [][2]string{
		{`function F(...values:Array<int64>):int64{return len(values);}`, `const F=(...values:Array<int64>):int64=>len(values);`},
		{`function F<T>(...values:Array<T>):Array<T>{return values;}`, `const F=<T>(...values:Array<T>):Array<T>=>values;`},
		{`function F<T extends integer=int64>(head:T=T(1),...values:Array<T>):T{return head;}`, `const F=<T extends integer=int64>(head:T=T(1),...values:Array<T>):T=>head;`},
	} {
		var code [2][]byte
		for i, s := range pair {
			b, err := generateCPPImport(t, s+`function result():int64{return 42;}`, sourcecompiler.Options{Emit: "kir"})
			if err != nil {
				t.Fatal(err)
			}
			code[i] = b
		}
		if !bytes.Equal(code[0], code[1]) {
			t.Fatal("rest arrow changed equivalent canonical KIR")
		}
	}
}
func TestCPPFrontendRestArrowsEffects(t *testing.T) {
	source := `function Mark(n:int64):int64{return n;}function Reset():void{}function Trace():uint64{return 0;}
const Gather=<T>(...values:Array<T>):Array<T>=>values;
const Head=<T>(head:T,copy:T=head,...values:Array<T>):Array<T>=>[head,copy,...values];
function Pair():Array<int64>{return [Mark(4),Mark(5)];}function Empty():Array<int64>{Mark(7);return [];}
function Observe():[8]uint64{
 Reset();const head=Head<int64>;const first=head(Mark(1));const second=head(Mark(2),Mark(3),...Pair(),Mark(6),...Empty());const trace=Trace();
 const collect=Gather<int64>;collect?.(Mark(8),...Empty());
 return [trace,Trace(),uint64(first.length),uint64(arrayRead(first,0).value),uint64(arrayRead(first,1).value),uint64(second.length),uint64(arrayRead(second,0).value),uint64(arrayRead(second,second.length-1).value)];}
function result():int64{return 42;}`
	cpp, names := dynamicAlgorithmTraceCPP(t, source)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){for(const auto v:%s())std::cout<<v<<' ';std::cout<<'\\n';}", names["Observe"])
	var trace uint64
	mark := func(n int64) int64 { trace = trace*10 + uint64(n); return n }
	first := []int64{mark(1)}
	first = append(first, first[0])
	second := []int64{mark(2), mark(3), mark(4), mark(5), mark(6)}
	mark(7)
	before := trace
	mark(8)
	mark(7)
	var want strings.Builder
	for _, v := range []uint64{before, trace, uint64(len(first)), uint64(first[0]), uint64(first[1]), uint64(len(second)), uint64(second[0]), uint64(second[len(second)-1])} {
		fmt.Fprint(&want, v, " ")
	}
	want.WriteByte('\n')
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, []byte(harness)...)), "", want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendRestArrowsLegacyDeclarations(t *testing.T) {
	TestCPPFrontendVariadicsRejections(t)
	testGenericRestRejections(t)
	TestCPPFrontendModuleArrowsRejections(t)
}
