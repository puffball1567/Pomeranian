package cppfrontendtest

import (
	"strings"
	"testing"
)

const arrayValueSearchSource = `function Evaluate(x:int64):int64{
 const values=[x,int64(2),x,int64(4)];const needle=int64(uint64(x)%7);
 let total=indexOf(values,needle)*3+lastIndexOf(values,needle)*7;
 if(includes(values,needle)){total+=11;}
 const words=["a","\0\xff","日本","a"];
 assert(indexOf(words,"a")==0);assert(lastIndexOf(words,"a")==3);assert(includes(words,"\0\xff"));
 const nested:int64[3][2]=[[x,1],[x,2],[x,1]];assert(indexOf(nested,[x,1])==0);assert(lastIndexOf(nested,[x,1])==2);
 const rows=[{name:"a",value:x},{name:"b",value:x},{name:"a",value:x}];
 assert(indexOf(rows,{name:"a",value:x})==0);assert(lastIndexOf(rows,{name:"a",value:x})==2);
 assert(!includes(rows,{name:"c",value:x}));
 const small:[3]uint8=[1,2,1];assert(indexOf(small,1)==0);assert(lastIndexOf(small,1)==2);
 const flags=[false,true,false];assert(indexOf(flags,true)==1);assert(lastIndexOf(flags,false)==2);
 const empty:[0]string=[];assert(indexOf(empty,"")==-1);assert(lastIndexOf(empty,"")==-1);assert(!includes(empty,""));
 includes(values,x);indexOf(values,x);lastIndexOf(values,x);
 return total;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArrayValueSearchDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arrayValueSearchSource, func(x int64) int64 {
		first, last := int64(-1), int64(-1)
		needle := int64(uint64(x) % 7)
		for i, v := range []int64{x, 2, x, 4} {
			if v == needle {
				if first < 0 {
					first = int64(i)
				}
				last = int64(i)
			}
		}
		total := first*3 + last*7
		if first >= 0 {
			total += 11
		}
		return total
	})
}

func TestCPPFrontendArrayValueSearchRejections(t *testing.T) {
	for _, expression := range []string{`includes([1],true)`, `indexOf([1])`, `lastIndexOf([1],1,0,0)`, `indexOf([uint8(1)],256)`, `includes([{a:1}],{b:1})`, `indexOf([[1]],[1,2])`, `indexOf([F],F)`, `includes([{f:F}],{f:F})`} {
		out, d, e := invoke(t, buildFrontend(t), `function F():int64{return 1;}function result():int64{const v=`+expression+`;return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", expression)
		}
	}
}

func TestCPPFrontendArrayValueSearchSingleEvaluation(t *testing.T) {
	for _, name := range []string{"includes", "indexOf", "lastIndexOf"} {
		out, d, e := invoke(t, buildFrontend(t), `function Values():[2]int64{return [1,2];}function Needle():int64{return 1;}function result():int64{const found=`+name+`(Values(),Needle());return 0;}`)
		if e != nil || strings.Count(string(out), `"op":"call"`) != 2 {
			t.Fatalf("%s: %v %s", name, e, d)
		}
	}
}

func TestCPPFrontendArrayValueSearchEagerNeedle(t *testing.T) {
	for _, name := range []string{"includes", "indexOf", "lastIndexOf"} {
		checkCPPFrontendTrap(t, `function Crash():int64{return 1/0;}function result():int64{const empty:[0]int64=[];const found=`+name+`(empty,Crash());return 0;}`)
	}
}
