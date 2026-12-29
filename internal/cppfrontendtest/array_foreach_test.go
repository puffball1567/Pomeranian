package cppfrontendtest

import (
	"strings"
	"testing"
)

const arrayForEachSource = `function Check(v:int64,i:int64):void{assert(v==i+10);}
function Evaluate(x:int64):int64{
 const a=[x,x+1,x+2];
 forEach(a,(v:int64):void=>assert(v==v));
 const ordered:int64[3]=[10,11,12];forEach(ordered,Check);
 const run=(values:[3]int64):void=>forEach(values,Check);run([10,11,12]);
 forEach([{value:x},{value:x+1}],(v:{value:int64}):void=>assert(v.value==v.value));
 const rows:int64[2][2]=[[1,2],[3,4]];forEach(rows,(row:[2]int64,i:int64):void=>assert(row[0]==i*2+1));
 forEach(["a","bb"],(s:string,i:int64):void=>assert(len(s)==i+1));
 const empty:[0]int64=[];const missing:(v:int64)=>void=null;forEach(empty,missing);
 const callbacks=[Check];forEach(ordered,callbacks[0]);
 forEach([true,false],(v:boolean,i:int64):void=>assert(v==(i==0)));
 forEach([uint8(1)],(v:uint8):void=>assert(v==uint8(1)));
 return a[0]+a[1]+a[2];
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArrayForEachDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arrayForEachSource, func(x int64) int64 {
		a := [3]int64{x, x + 1, x + 2}
		for i, v := range [3]int64{10, 11, 12} {
			if v != int64(i)+10 {
				panic("index mismatch")
			}
		}
		return a[0] + a[1] + a[2]
	})
}

func TestCPPFrontendArrayForEachRejections(t *testing.T) {
	for _, body := range []string{
		`forEach([1]);`, `forEach([1],(v:int64):void=>assert(true),0);`,
		`forEach(1,(v:int64):void=>assert(true));`,
		`forEach([1],(v:int64):int64=>v);`,
		`forEach([1],(v:uint8):void=>assert(true));`,
		`forEach([1],(v:int64,i:uint64):void=>assert(true));`,
		`const value=forEach([1],(v:int64):void=>assert(true));`,
		`assert(forEach([1],(v:int64):void=>assert(true)));`,
		`let x=1;forEach([1],(v:int64):void=>assert(v==x));`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid forEach accepted: %s", body)
		}
	}
}

func TestCPPFrontendArrayForEachTraps(t *testing.T) {
	for _, body := range []string{
		`const cb:(v:int64)=>void=null;forEach([int64(1)],cb);`,
		`const values:int64[3]=[0,1,2];forEach(values,(v:int64):void=>assert(v!=2));`,
		`forEach([int64(1)/0],(v:int64):void=>assert(true));`,
		`const a:[0]int64=[];const cbs:[0](v:int64)=>void=[];let i=0;forEach(a,cbs[i]);`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}

func TestCPPFrontendArrayForEachSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Input():[2]int64{return [1,2];}
 function Check(v:int64):void{assert(v>0);}
 function Callback():(v:int64)=>void{return Check;}
 function result():int64{forEach(Input(),Callback());return 0;}`)
	if e != nil {
		t.Fatalf("%v %s", e, d)
	}
	if strings.Count(string(out), `"op":"call"`) != 2 {
		t.Fatal("array or callback evaluation duplicated")
	}
}
