package cppfrontendtest

import (
	"strings"
	"testing"
)

const arrayCopySource = `type Row={value:int64,flag:boolean};
function Plus(x:int64):int64{return x+1;}
function Minus(x:int64):int64{return x-1;}
function Evaluate(x:int64):int64{
 const a:int64[3]=[x,2,3];let b=toReversed(a);b[0]=9;
 const c=withElement(a,uint64(x)%uint64(3),x+4);
 const rows:[2]Row=[{value:x,flag:true},{value:7,flag:false}];
 const reversed=toReversed(rows);const replaced=withElement(rows,1,{value:x+1,flag:true});
 const matrix:int64[2][2]=[[x,2],[3,4]];const changed=withElement(toReversed(matrix),0,[5,x]);
 const callbacks:[2](value:int64)=>int64=[Plus,Minus];
 const f=withElement(toReversed(callbacks),0,Plus);
 const empty:[0]int64=[];assert(len(toReversed(empty))==0);
 const singleton:[1]boolean=[true];assert(toReversed(singleton)[0]);
 return a[0]+b[2]+c[0]+c[1]+c[2]+reversed[0].value+replaced[1].value+rows[1].value+changed[0][1]+changed[1][0]+matrix[0][0]+f[0](x);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArrayCopyDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arrayCopySource, func(x int64) int64 {
		a := [3]int64{x, 2, 3}
		b := a
		for i := 0; i < len(b)/2; i++ {
			b[i], b[len(b)-1-i] = b[len(b)-1-i], b[i]
		}
		b[0] = 9
		c := a
		c[uint64(x)%3] = x + 4
		return a[0] + b[2] + c[0] + c[1] + c[2] + 7 + (x + 1) + 7 + x + x + x + (x + 1)
	})
}

func TestCPPFrontendArrayCopyRejections(t *testing.T) {
	for _, expr := range []string{"toReversed()", "toReversed(1)", "toReversed([1],[2])", "withElement([1],0)", "withElement([1],0,2,3)", "withElement([1],true,2)", "withElement([1],0,true)", "withElement([1],-1,2)", "withElement([1],1,2)", "withElement([[1]],0,[2,3])", "withElement([uint8(1)],0,256)"} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{const x=`+expr+`;return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", expr)
		}
	}
}

func TestCPPFrontendArrayCopyTraps(t *testing.T) {
	for _, body := range []string{
		`const i=-1;return withElement([1],i,2)[0];`,
		`const i=1;return withElement([1],i,2)[0];`,
		`const i=uint64(18446744073709551615);return withElement([1],i,2)[0];`,
		`const a:[0]int64=[];const i=0;return len(withElement(a,i,1));`,
		`return len(toReversed([1/0]));`,
		`return withElement([1],0,1/0)[0];`,
	} {
		checkCPPFrontendTrap(t, `function result():int64{`+body+`}`)
	}
}

func TestCPPFrontendArrayCopySingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Source():[2]int64{return [1,2];}function Index():int64{return 0;}function Value():int64{return 3;}function result():int64{return withElement(toReversed(Source()),Index(),Value())[0];}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 3 {
		t.Fatalf("duplicated operands: %v %s", e, d)
	}
}
