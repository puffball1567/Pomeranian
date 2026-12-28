package cppfrontendtest

import (
	"strings"
	"testing"
)

const arrayAlgorithmsSource = `function Plus(v:int64):int64{return v+2;}
function Fold(a:int64,v:int64):int64{return a*3+v;}
function Evaluate(x:int64):int64{
 let source=[x,x+1,x+2];let mapped=map(source,Plus);mapped[0]+=7;
 const records=map(source,(v:int64):{value:int64}=>({value:v+1}));
 const rows=map(source,(v:int64):[2]int64=>[v,v+1]);
 const extracted=map(records,({value}: {value:int64}):int64=>value);
 const sum=reduce(source,Fold,x);
 const state=reduce(source,(a:{sum:int64},v:int64):{sum:int64}=>({sum:a.sum+v}),{sum:x});
 const yes=every(source,(v:int64):boolean=>v==v);
 const found=some(source,(v:int64):boolean=>v<0);
 const empty:[0]int64=[];const nilmap:(v:int64)=>int64=null;const nilpred:(v:int64)=>boolean=null;const nilfold:(a:int64,v:int64)=>int64=null;
 const unused=map(empty,nilmap);const start=reduce(empty,nilfold,x);
 const small=reduce([uint8(1),uint8(2)],(a:uint8,v:uint8):uint8=>a+v,0);
 map(source,Plus);
 return mapped[0]+source[0]+rows[1][1]+extracted[2]+sum+state.sum+(yes?1:0)+(found?1:0)+start+len(unused)+(every(empty,nilpred)?1:0)+(some(empty,nilpred)?1:0)+int64(small);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArrayAlgorithmsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arrayAlgorithmsSource, func(x int64) int64 {
		source := [3]int64{x, x + 1, x + 2}
		var mapped, extracted [3]int64
		var rows [3][2]int64
		sum, state := x, x
		found := false
		for i, v := range source {
			mapped[i] = v + 2
			extracted[i] = v + 1
			rows[i] = [2]int64{v, v + 1}
			sum = sum*3 + v
			state += v
			if v < 0 {
				found = true
			}
		}
		mapped[0] += 7
		flag := int64(0)
		if found {
			flag = 1
		}
		return mapped[0] + source[0] + rows[1][1] + extracted[2] + sum + state + 1 + flag + x + 1 + 3
	})
}

func TestCPPFrontendArrayAlgorithmsShortCircuit(t *testing.T) {
	source := `function Predicate(v:int64):boolean{if(v==0){return false;}return 1/0==0;}
 function Match(v:int64):boolean{if(v==1){return true;}return 1/0==0;}
 function Evaluate(x:int64):int64{const ascend:int64[2]=[0,1];const descend:int64[2]=[1,0];return x+(every(ascend,Predicate)?10:2)+(some(descend,Match)?3:10);}
 function result():int64{return Evaluate(5);}`
	checkScalarLoopDifferential(t, source, func(x int64) int64 { return x + 5 })
}

func TestCPPFrontendArrayAlgorithmsRejections(t *testing.T) {
	for _, body := range []string{
		`const a=map(1,(v:int64):int64=>v);`, `const a=map([1],1);`, `const a=map([1]);`,
		`const a=map([1],(v:uint8):uint8=>v);`, `const a=map([1],(v:int64):void=>{});`,
		`const a=every([1],(v:int64):int64=>v);`, `const a=some([1],(a:int64,b:int64,c:int64):boolean=>true);`,
		`const a=reduce([1],(a:int64,v:int64):int64=>a+v);`,
		`const a=reduce([1],(a:boolean,v:int64):int64=>v,true);`,
		`const a=reduce([1],(a:uint8,v:int64):uint8=>a,256);`,
		`const a=map(repeat(1,4096),(v:int64):[2]int64=>[v,v]);`,
		`let x=1;const cb=(v:int64):int64=>v+x;const a=map([1],cb);`,
		`const a:[1]int64=map([1,2],(v:int64):int64=>v);`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid algorithm: %s", body)
		}
	}
}

func TestCPPFrontendArrayAlgorithmsSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Values():[2]int64{return [1,2];}function Plus(v:int64):int64{return v+1;}function Callback():(v:int64)=>int64{return Plus;}function result():int64{return map(Values(),Callback())[0];}`)
	if e != nil {
		t.Fatalf("%v %s", e, d)
	}
	if strings.Count(string(out), `"op":"call"`) != 2 {
		t.Fatal("algorithm duplicates source or callback")
	}
}

func TestCPPFrontendArrayAlgorithmsTraps(t *testing.T) {
	for _, body := range []string{
		`const cb:(v:int64)=>int64=null;map([int64(1)],cb);`,
		`const cb:(v:int64)=>boolean=null;every([int64(1)],cb);`,
		`const cb:(a:int64,v:int64)=>int64=null;reduce([int64(1)],cb,0);`,
		`map([int64(1)],(v:int64):int64=>1/0);`,
		`every([int64(0),int64(1)/0],(v:int64):boolean=>false);`,
		`const empty:[0]int64=[];reduce(empty,(a:int64,v:int64):int64=>a,int64(1)/0);`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}
