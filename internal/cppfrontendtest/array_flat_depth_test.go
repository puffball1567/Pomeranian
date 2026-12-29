package cppfrontendtest

import (
	"strings"
	"testing"
)

const arrayFlatDepthSource = `function Plus(x:int64):int64{return x+1;}
function Evaluate(x:int64):int64{
 const cube=[[[x,x+1],[x+2,x+3]],[[x+4,x+5],[x+6,x+7]]];
 let output=flat(cube,2);assert(output==flat(flat(cube)));output[0]=9;assert(cube[0][0][0]==x);
 const deep=[[[[[[[[x]]]]]]]];assert(flat(deep,7)==[x]);
 const empty:[2][0][3]int64=[[],[]];assert(len(flat(empty,2))==0);
 const zero:[1][2][0]int64=[[[],[]]];assert(len(flat(zero,2))==0);
 const names=[[["a","b"]]];let texts=flat(names,2);texts[0]="changed";assert(names[0][0][0]=="a");
 const records=[[[{value:x}]]];let values=flat(records,2);values[0].value=99;assert(records[0][0][0].value==x);
 const callbacks=flat([[[Plus]]],2);assert(callbacks[0](x)==x+1);
 const narrow:[1][1][2]uint8=[[[1,2]]];assert(flat(narrow,2)==[uint8(1),uint8(2)]);
 let total:int64=0;for(const v of output){total+=v;}return total+flat(deep,7)[0];
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArrayFlatDepthDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arrayFlatDepthSource, func(x int64) int64 {
		cube := [2][2][2]int64{{{x, x + 1}, {x + 2, x + 3}}, {{x + 4, x + 5}, {x + 6, x + 7}}}
		var out [8]int64
		index := 0
		for _, plane := range cube {
			for _, row := range plane {
				for _, v := range row {
					out[index] = v
					index++
				}
			}
		}
		out[0] = 9
		total := x
		for _, v := range out {
			total += v
		}
		return total
	})
}
func TestCPPFrontendArrayFlatDepthRejections(t *testing.T) {
	for _, body := range []string{`flat([[1]],0);`, `flat([[1]],-1);`, `flat([[1]],8);`, `flat([[1]],2);`, `flat([[[1]]],true);`, `const n=2;flat([[[1]]],n);`, `flat([[[1]]],6+2);`, `const a:[1][1]int64=flat([[[1]]],2);`} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid depth accepted: %s", body)
		}
	}
}
func TestCPPFrontendArrayFlatDepthEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Source():[1][1][1]int64{return [[[1]]];}function result():int64{return flat(Source(),2)[0];}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 1 || strings.Count(string(out), `"op":"array-flat"`) != 2 {
		t.Fatalf("invalid lowering: %v %s", e, d)
	}
}
func TestCPPFrontendArrayFlatDepthTraps(t *testing.T) {
	checkCPPFrontendTrap(t, `function result():int64{const a=flat([[[1/0]]],2);return len(a);}`)
}
